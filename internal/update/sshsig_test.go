package update

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The files in testdata were made with ssh-keygen and two throwaway keys whose
// private halves were deleted.
func trustFixtureKeys(t *testing.T, names ...string) {
	t.Helper()
	orig := trustedSigners
	t.Cleanup(func() { trustedSigners = orig })
	trustedSigners = nil
	for _, name := range names {
		trustedSigners = append(trustedSigners, strings.Fields(readFile(t, filepath.Join("testdata", name)))[1])
	}
}

func TestVerifySignatureFromSSHKeygen(t *testing.T) {
	message := []byte(readFile(t, "testdata/message.txt"))
	trustFixtureKeys(t, "ed25519.pub", "ecdsa.pub")
	cases := []struct {
		file    string
		message []byte
		want    string // "" -> valid
	}{
		{"sha512.sig", message, ""},
		{"sha256.sig", message, ""},
		{"sha512.sig", append(slices.Clone(message), 'x'), "imza dosyayla uyuşmuyor"},
		{"namespace-git.sig", message, "ad alanı"},
		{"ecdsa.sig", message, "yalnızca ed25519"},
		{"ed25519.pub", message, "SSH imza dosyası değil"},
	}
	for _, tc := range cases {
		err := verifySignature(tc.message, []byte(readFile(t, filepath.Join("testdata", tc.file))))
		if tc.want == "" && err != nil {
			t.Errorf("%s: %v", tc.file, err)
		}
		if tc.want != "" && (!errors.Is(err, ErrSignature) || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: want %q, got %v", tc.file, tc.want, err)
		}
	}
}

func TestVerifySignatureRejectsUnknownKey(t *testing.T) {
	err := verifySignature([]byte(readFile(t, "testdata/message.txt")), []byte(readFile(t, "testdata/sha512.sig")))
	if !errors.Is(err, ErrSignature) || !strings.Contains(err.Error(), "anahtar tanınmıyor") {
		t.Fatalf("a valid signature by a stranger must be refused, got %v", err)
	}
}

// Every cut or flipped byte must be an error, never a panic or a pass.
func TestVerifySignatureDamaged(t *testing.T) {
	message := []byte("sums")
	good := signForTest(message)
	if err := verifySignature(message, good); err != nil {
		t.Fatal(err)
	}
	for i := range good {
		if err := verifySignature(message, good[:i]); err == nil && strings.TrimSpace(string(good[i:])) != "" {
			t.Fatalf("accepted a signature cut at byte %d", i)
		}
	}
	if _, ok := sshStrings([]byte{0xff, 0xff, 0xff, 0xff, 1}, 1); ok {
		t.Fatal("length beyond the data must fail")
	}
	if _, ok := sshStrings([]byte{0, 0, 0, 1, 1, 9}, 1); ok {
		t.Fatal("trailing bytes must fail")
	}
}

func TestSelfCheckUsesRealRelease(t *testing.T) {
	if err := SelfCheck(); err != nil {
		t.Fatal(err)
	}
}

// The key in the binary and the published key file must be the same.
func TestTrustedSignersMatchRepositoryFile(t *testing.T) {
	data, err := os.ReadFile("../../release-signers")
	if err != nil {
		t.Fatal(err)
	}
	var published []string
	for line := range strings.Lines(string(data)) {
		if f := strings.Fields(line); len(f) == 4 && f[1] == `namespaces="file"` && f[2] == sigKeyType {
			published = append(published, f[3])
		}
	}
	built := trustedSigners[:len(trustedSigners)-1] // TestMain added its own
	if !slices.Equal(published, built) {
		t.Fatalf("release-signers %v != trustedSigners %v", published, built)
	}
}

func TestGoreleaserSetsOfficialFlag(t *testing.T) {
	const flag = "-X github.com/Mefamex/GSBwifi-alive/internal/update.official={{ not .IsSnapshot }}"
	if !strings.Contains(readFile(t, "../../.goreleaser.yaml"), flag) {
		t.Fatalf(".goreleaser.yaml must set %s", flag)
	}
	if Official() || CanAutoUpdate() {
		t.Fatal("a build without the flag must not update itself")
	}
}
