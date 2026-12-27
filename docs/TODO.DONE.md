# TODO.DONE - gsbwifi-alive

> **Recording Rules:**  
> 1. **Reverse Chronological:** Always prepend the latest finished item at the **top**.  
> 2. **Repeatable Verification (No Raw Log Dumps):** Record the **repeatable command + short result** (`just verify → 26 passed, exit 0`); do not paste raw terminal logs. Authoritative verification proof lives in **CI/CD**; this line is a concise audit trail.  
> 3. **Sync with `TODO.md`:** Remove the finished item from [`TODO.md`](./TODO.md) (do not leave checked-off clutter behind).  
> 4. **Timestamp:** Use `YYYY-MM-DD HH:MM` in local time; include timezone offset if collaborating across zones (e.g., `2026-11-10 14:30 +03:00`).  
> 5. **Rolling Window:** Keep only the last **10-15 finished items** here so startup token cost stays flat. Once this file exceeds 15 items (or at month boundary), move the oldest entries into `docs/archive/todo.done/YYYY-MM.md` (e.g., `2026-11.md`), keeping newest-first order inside each monthly file.  
> 6. **Archive Read Rule:** Agents **never** read `docs/archive/` on session startup; use `grep` only when investigating historical work.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---


### 2026-12-27 17:41 +03:00 - Login next to a running `run` shown in `status`
- **Root cause:** next to a live `run`, `once` runs with `SkipStateWrite` to protect the `state.json` of `run`, which also dropped its `login_in_progress`; `check --test-login` never saved it at all.
- **Changes:** each such login announces itself in its own `login-<pid>.json` (`internal/plugin/login_marker.go`), which `status` merges on read; a reaped PID or an age of 5 minutes ends it, and removal is retried briefly for Windows. `state.json` is not written, `schema_version` stays 1. Contract paragraphs in both READMEs updated.
- **Verification:** `make verify`, `make staticcheck` → exit 0; `internal/cli/login_in_progress_test.go` (fails without the fix), `internal/plugin/login_marker_test.go`. Not tried on the real GSBWIFI network.

### 2026-12-27 09:16 +03:00 - v0.1.11 published
- **Changes:** tag `v0.1.11` on `58a1e52` (PR #53); the draft was published after the release run finished green.
- **Verification:** `sha256sum -c checksums.txt` and `gh attestation verify` ok for the six archives (attestation also for `checksums.txt`); Linux binary reports v0.1.11; `govulncheck -mode=binary` → no vulnerabilities. Not tried on the real GSBWIFI network.

### 2026-12-27 09:08 +03:00 - Release v0.1.11 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PR #51); PR #52 (integration contract) is included.
- **Verification:** `make verify` → exit 0. Not tried on the real GSBWIFI network; the live tests stay open in `docs/TODO.md`.

### 2026-12-27 09:00 +03:00 - Integration contract for status consumers
- **Changes:** READMEs state when a consumer may treat the connection as healthy, the stale threshold, the login-in-progress states and the command path for a manifest kept elsewhere; test that `state.json` never carries the credentials.
- **Verification:** `make verify` → exit 0. No product code changed.

### 2026-12-23 00:47 +03:00 - Rejected quota login explained to the user
- **Root cause:** after a rejection seen only by the quota login, `run` stays `connected`; the user got one warning that scrolls away and `kota hata      invalid_credentials` in `status`, so a changed portal password was noticed only when the internet dropped.
- **Changes:** one Turkish text for `status`, `check`, `quota` and the `run` window (first rejection, then at most once per 24 h), a short one for `captcha_required` (`internal/cli/quota_rejection.go`); the stop notice in the log no longer repeats it. A verified main login clears a saved credential or CAPTCHA `quota_error` at once; `status` and `check` print no text for a stale status or credentials saved after the last check. JSON fields, login behavior and exit codes unchanged. V-3 approved by Mefamex (`docs/ASK.md`).
- **Verification:** `go test -race -count=1 ./...`, `make staticcheck` → exit 0; `internal/cli/quota_rejection_test.go`, `TestRejectionNumber`. Not tried on the real network (`docs/TODO.md`).

### 2026-12-22 20:37 +03:00 - Release v0.1.10 published, attestation verified
- **Changes:** first release with build provenance (PR #43); records and live-test steps from #48; versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PR #49).
- **Verification:** release run 51125167326 green including the attest step, no re-run needed; `sha256sum -c checksums.txt` ok for all 6 archives; `gh attestation verify <file> --repo Mefamex/GSBwifi-alive` ok for all 6 archives and `checksums.txt`; same asset set as v0.1.9; Linux amd64 binary reports v0.1.10, built with go1.27.5, `govulncheck -mode=binary` found nothing; the installed v0.1.9 reports v0.1.10 as available.

### 2026-12-22 20:29 +03:00 - Release v0.1.10 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PRs #42-#48).
- **Verification:** `make verify` → exit 0. Not tried on the real GSBWIFI network; the live tests stay open in `docs/TODO.md`.

### 2026-12-22 20:13 +03:00 - Quota refresh no longer resends rejected credentials (#46)
- **Root cause:** decision V-3 stops automatic login after `invalid_credentials`, but the quota refresh did not know about it: while the internet was up, `run` posted the same rejected credentials every 15-30 minutes, also when automatic login was already stopped. A broken `config.yaml` also counted as a credential change and sent the old password once more.
- **Changes:** `Portal.QuotaWithoutLogin` (kept session or a page that opens without login) while quota login is suspended; first quota `invalid_credentials` or 3 `captcha_required` in a row suspends it (`internal/daemon/quota_login.go`, `credentials.go`); the kept web session survives HTTP 5xx and timeouts and is given up after 12 failed reads (`internal/portal/quota_session.go`); empty credentials are never posted. `status --json` keeps its fields.
- **Verification:** `make verify` → exit 0; new daemon tests (fake clock, 1 credential send instead of 6 in 6 refreshes before the fix) and portal tests (`QuotaWithoutLogin` never posts a login). Not tested on the real network (`docs/TODO.md`).

### 2026-12-22 20:04 +03:00 - Unlimited quota no longer reads as used up, unrecognized quota page has its own reason (#44)
- **Root cause:** `parseRemainingQuota` turned any digit-free cell text containing "quota" or "kota" into 0 MB, so "Unlimited quota" would have shown "kota bitti"; a page that was not understood at all had no distinct log reason.
- **Changes:** only whole known used-up sentences count as 0 MB, unlimited wording and anything else is an error wrapping `portal.ErrQuotaPageUnrecognized`; `ReasonOf` returns `quota_page_unrecognized`; `logs inspect` gives its own advice (`internal/portal/quota_remaining.go`, `reason.go`, `internal/logx/analyze_recommend.go`). `error_code` stays `http_error`.
- **Verification:** `make verify` → exit 0; `internal/portal/quota_page_reason_test.go`, `internal/logx/analyze_quota_reason_test.go`, `quota_expired_test.go` unchanged and green. Live check open in `docs/TODO.md`.

### 2026-12-22 20:03 +03:00 - Tests no longer reach the real portal, more coverage (#45, #47)
- **Root cause:** until now `make test`, `make verify` and the pre-push hook could contact the real GSBWIFI portal with fake credentials, because production `internal/cli/runtime.go` called `portal.New` and bypassed the `newPortalClient` seam, and some tests stubbed only `test_url`, so the default `login_url` stayed real. The docs test also walked into `.claude/worktrees` checkouts.
- **Changes:** `internal/cli` tests use the `newPortalClient` seam with a loopback-only transport that fails the whole run on any other dial (`internal/cli/main_test.go`); #47 adds a test against direct `portal.New` calls in non-test `internal/cli` files and sets `Proxy=nil` on the guard transport; repository walks skip nested checkouts; `gofmt` in the Makefile covers `cmd` and `internal` only; new tests for `internal/fsutil`, `internal/open` and `internal/cli`. Coverage: `fsutil` 61.8 → 70.6 %, `open` 0 → 100 %, `cli` 64.0 → 70.6 %.
- **Verification:** `make verify` → exit 0; `go test -count=1 ./...` runs without any non-loopback dial.

### 2026-12-22 19:52 +03:00 - Release archives carry build provenance (#43)
- **Changes:** `release.yml` attests `dist/*.tar.gz`, `dist/*.zip` and `dist/checksums.txt` with `actions/attest@v4` (permissions `id-token`, `attestations`); `.goreleaser.yaml` `release.replace_existing_draft: true` so a re-run leaves one draft; short "verify a download" note in both READMEs; `docs/NOTES.md` section 7.
- **Verification:** `actionlint` and `goreleaser check` clean, `go test ./cmd/...` ok. The workflow runs only on a tag, so the attest step is not yet seen; check on the next release in `docs/TODO.md`.

### 2026-12-19 03:25 +03:00 - Release v0.1.9 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PRs #31-#33, #39).
- **Verification:** `make verify` → exit 0. Live on GSBWIFI (Linux, Go 1.27.5 build): `once` exit 0; `run` 150 s, 3 of 3 checks connected; a second build with a 75-90 s quota gap ran 300 s: silent probe, login verified at the first attempt, 4 of 4 quota reads, clean stop.

### 2026-12-19 02:50 +03:00 - All dependencies raised by hand, releases built with stable Go
- **Root cause (release toolchain):** `release.yml` took the Go version from `go.mod`, so v0.1.8 was built with Go 1.25.0; `govulncheck -mode=binary` listed 65 standard library findings in it.
- **Changes:** Go 1.26.0 minimum, `x/term` v0.49.0, `x/sys` v0.51.0, `gopkg.in/yaml.v3` → `go.yaml.in/yaml/v3` v3.0.6, `goversioninfo` v1.7.0, `checkout` v7, `setup-go` v7, `gitleaks-action` v3, `goreleaser-action` v7; release and build jobs use stable Go. `staticcheck` v0.8.2 and `govulncheck` v1.11.0 were already the newest.
- **Verification:** `make verify`, `make staticcheck`, `make vuln` → exit 0; `goreleaser check` and `make snapshot` with GoReleaser v2.20.6. `goreleaser-action` v7 itself runs only on a tag. Portal login not tried on GSBWIFI.

### 2026-12-19 01:30 +03:00 - Quota refresh reuses the portal web session
- **Changes:** `Portal.QuotaSession` keeps the quota cookie jar in memory, falls back to a single fresh login when it no longer shows the quota page, drops it on any error; `web_session` field in `phase=quota` log lines (`internal/portal/quota_session.go`, `internal/daemon/quota.go`).
- **Verification:** `go test -count=1 ./...` → ok; `internal/portal/quota_session_test.go` (reuse, expiry by redirect and by login form, error, forget). Live observation still open in `docs/TODO.md`.

### 2026-12-19 01:20 +03:00 - Tests for self-update error paths and the run loop
- **Changes:** `internal/update/apply_errors_test.go` (bad release JSON, missing assets/checksums, unsafe URL schemes, failed downloads, checksum and archive errors, symlink and missing targets, Windows zip, backup sweep, redirect limits); `internal/cli/cmd_run_loop_test.go` (graceful stop on stop request, `run --replace` takeover, update notifier shutdown, bad flags, `once` keeps a live daemon's status). Coverage: `internal/update` 66% → 86%, `runDaemon` 0% → 78%, `runForeground` 68% → 100%. No production code changed.
- **Verification:** `make verify` → exit 0; new tests pass 10× under `-race`.
