package update

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// autoFixture is a release server with a clock the test moves.
type autoFixture struct {
	rel    *fakeRelease
	srv    *httptest.Server
	opts   ApplyOptions
	server time.Time // GitHub's clock
}

func newAutoFixture(t *testing.T) *autoFixture {
	t.Helper()
	f := &autoFixture{server: time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)}
	f.rel = &fakeRelease{archive: goodArchive(t), date: func() time.Time { return f.server }}
	f.srv = f.rel.serve(t)
	f.opts = testOptions(f.srv, writeTarget(t), t.TempDir())
	// A local clock years off must not matter.
	f.opts.Now = func() time.Time { return time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC) }
	return f
}

func (f *autoFixture) check(t *testing.T) AutoResult {
	t.Helper()
	res, err := Auto(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAutoWaits72HoursOfServerTime(t *testing.T) {
	f := newAutoFixture(t)
	start := f.server
	res := f.check(t)
	if res.Installed || res.Latest != testTag || !res.InstallAt.Equal(start.Add(72*time.Hour)) {
		t.Fatalf("first sight: %+v", res)
	}
	if at, ok := InstallsAt(f.opts.StateDir, testTag); !ok || !at.Equal(res.InstallAt) {
		t.Fatalf("InstallsAt = %v %v", at, ok)
	}
	f.server = start.Add(72*time.Hour - time.Second)
	if res := f.check(t); res.Installed {
		t.Fatal("installed one second early")
	}
	assertTargetUnchanged(t, f.opts.TargetPath)
	f.server = start.Add(72 * time.Hour)
	if res := f.check(t); !res.Installed {
		t.Fatalf("not installed after 72 h: %+v", res)
	}
	if got := readFile(t, f.opts.TargetPath); got != "new" {
		t.Fatalf("program is %q", got)
	}
}

func TestAutoStartsAgainWhenChecksumsChange(t *testing.T) {
	f := newAutoFixture(t)
	f.check(t)
	f.server = f.server.Add(73 * time.Hour)
	f.rel.checksums = func(hash string) string { return hash + "  " + testAsset + "\n# changed\n" }
	res := f.check(t)
	if res.Installed || !res.Changed || !res.InstallAt.Equal(f.server.Add(72*time.Hour)) {
		t.Fatalf("changed checksums.txt must restart the wait: %+v", res)
	}
}

func TestAutoStartsAgainForNewerRelease(t *testing.T) {
	f := newAutoFixture(t)
	f.check(t)
	f.server = f.server.Add(73 * time.Hour)
	f.rel.tag = "v0.2.1"
	if res := f.check(t); res.Installed || res.Changed || res.Latest != "v0.2.1" {
		t.Fatalf("a newer release needs its own wait: %+v", res)
	}
}

func TestAutoCorrectsFirstSightInTheFuture(t *testing.T) {
	f := newAutoFixture(t)
	f.check(t)
	st, _ := readSoak(f.opts.StateDir)
	st.FirstSeen = f.server.AddDate(3, 0, 0)
	if err := writeState(f.opts.StateDir, soakName, st); err != nil {
		t.Fatal(err)
	}
	if res := f.check(t); !res.InstallAt.Equal(f.server.Add(72 * time.Hour)) {
		t.Fatalf("wait ends at %v", res.InstallAt)
	}
}

func TestAutoIgnoresUnsignedDeletedAndBlacklisted(t *testing.T) {
	f := newAutoFixture(t)
	f.rel.signature = func([]byte) []byte { return nil }
	if _, err := Auto(context.Background(), f.opts); !errors.Is(err, ErrSignature) {
		t.Fatalf("unsigned release: %v", err)
	}
	if _, ok := readSoak(f.opts.StateDir); ok {
		t.Fatal("an unsigned release must not start the wait")
	}
	f.rel.signature = nil
	f.check(t)
	f.server = f.server.Add(80 * time.Hour)
	f.rel.tag = "v0.1.5" // v0.2.0 was deleted, the previous one is the latest again
	if res := f.check(t); res.Installed || res.Latest != "" {
		t.Fatalf("deleted release: %+v", res)
	}
	f.rel.tag = testTag
	if err := writeState(f.opts.StateDir, blacklistName, []failedUpdate{{Version: testTag}}); err != nil {
		t.Fatal(err)
	}
	if res := f.check(t); res.Installed || res.Latest != "" {
		t.Fatalf("blacklisted release: %+v", res)
	}
	if res := Apply(context.Background(), f.opts); res.Updated || !strings.Contains(res.Error, "geri alınmıştı") {
		t.Fatalf("--apply of a blacklisted release: %+v", res)
	}
	assertTargetUnchanged(t, f.opts.TargetPath)
}

func TestAutoAsksAgainBeforeInstalling(t *testing.T) {
	f := newAutoFixture(t)
	f.check(t)
	f.server = f.server.Add(73 * time.Hour)
	f.opts.Wanted = func() bool { return false } // switched off during the download
	if res, err := Auto(context.Background(), f.opts); !errors.Is(err, ErrNotWanted) || res.Installed {
		t.Fatalf("%+v %v", res, err)
	}
	assertTargetUnchanged(t, f.opts.TargetPath)
	if _, ok := LoadPending(f.opts.StateDir); ok {
		t.Fatal("record written for an update that was not installed")
	}
}

func TestAutoDue(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		st   soakState
		want bool
	}{
		{"never checked", soakState{}, true},
		{"checked an hour ago", soakState{CheckedAt: now.Add(-time.Hour)}, false},
		{"checked a day ago", soakState{CheckedAt: now.Add(-24 * time.Hour)}, true},
		{"clock went back", soakState{CheckedAt: now.Add(time.Hour)}, true},
		{"wait over since the last check", soakState{Version: testTag, FirstSeen: now.Add(-72 * time.Hour), CheckedAt: now.Add(-time.Hour)}, true},
		{"already tried after the wait", soakState{Version: testTag, FirstSeen: now.Add(-73 * time.Hour), CheckedAt: now.Add(-time.Minute)}, false},
	}
	for _, tc := range cases {
		if err := writeState(dir, soakName, tc.st); err != nil {
			t.Fatal(err)
		}
		if got := AutoDue(dir, now); got != tc.want {
			t.Errorf("%s: AutoDue = %v", tc.name, got)
		}
	}
}
