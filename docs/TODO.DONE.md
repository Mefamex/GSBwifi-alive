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





### 2026-12-28 01:26 +03:00 - Linux launcher of v0.1.13 in a terminal
- **Changes:** released linux_amd64 archive, empty temporary HOME, portal and test URLs on a closed local port: `gsbwifi-alive-launcher.sh` asked for the credentials on the first start without echoing the password, kept `run` open, ended with Ctrl+C and Enter (exit 0, `running: false`), and asked nothing on the second start. Raw `WARN` log lines appear beside the progress lines (`ASK.md` Q-1).
- **Verification:** scripted pseudo-terminal run, both starts; no desktop double-click, Windows or macOS.

### 2026-12-28 01:16 +03:00 - Support bundle no longer repeats the log
- **Changes:** `summary.txt` keeps header and settings only.
- **Verification:** `go test ./internal/logx/` → ok.

### 2026-12-28 01:16 +03:00 - Live GSBWIFI tests on v0.1.13
- **Changes:** agent run with Mefamex approval, computer returned to the home Wi-Fi afterwards. `once` on an already logged-in session (no new portal login), `quota` (used-up Total shows 0 MB), `status --json` and `paths --json` while `run` is open, `status` after `stop` (`running: false`; `stale`/`disconnected` once 180 s old), the plugin loads in `nerve plugins list` without error, `once` next to `run`, `logs export`, `stop`, `logout`; outage record (radio off 150 s, `offline_seconds=120`, `failed_checks=12`, same entry in `logs inspect --json`); released-build `daily_summary` for 2026-12-27 equal to the `status` row (2 outages, 40 s, 1 login, 0 MB), no second line after a restart. The log and the bundle hold neither the T.C. number nor the password.
- **Verification:** script output and log read after the run; internet worked on GSBWIFI although the Total package was used up. Suspend/resume, rejected password, web-session reuse, Windows and macOS not tried. The support bundle duplication was found here and fixed.

### 2026-12-28 01:02 +03:00 - status `running` needs the run lock
- **Changes:** `status` reports `running: false` for a state file whose PID was reused after a killed `run` (found in the review of PR #63).
- **Verification:** `make verify` → exit 0; new test fails without the check. Not tried on Windows.

### 2026-12-28 00:34 +03:00 - v0.1.13 published
- **Changes:** tag `v0.1.13` on `a072b76` (PR #64); Mefamex signed the draft with `scripts/sign-release.sh`; published after the release run finished green.
- **Verification:** `sha256sum -c checksums.txt` and `gh attestation verify` ok for the six archives (attestation also for `checksums.txt`); `ssh-keygen -Y verify` of the uploaded `checksums.txt.sig` against `release-signers` ok; Linux binary reports v0.1.13. Not tried on GSBWIFI or Windows.

### 2026-12-28 00:19 +03:00 - Release v0.1.13 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PRs #62, #63).
- **Verification:** `make verify`, `make staticcheck`, `make vuln`, `gitleaks detect` → clean; `nerve plugins stop` ended a real `run` started outside systemd (temporary folders, fake credentials). Not tried on the real GSBWIFI network or on Windows.

### 2026-12-28 00:02 +03:00 - `stop` command
- **Changes:** `gsbwifi-alive stop` ends a running `run` through the `run --replace` stop request; exit 6 when nothing runs (requested by the NerveDispatch GUI session).
- **Verification:** `make verify` → exit 0; a real `run` with fake credentials in temporary folders was stopped with `stop`. Not tried on Windows or on GSBWIFI.

### 2026-12-27 20:42 +03:00 - `settings set --tc-stdin`
- **Changes:** the T.C. number can be read from stdin, so it stays out of the process list; a UTF-8 BOM before piped input is skipped (PR #62).
- **Verification:** `make verify` → exit 0. A second agent reviewed it (test gap and BOM case fixed); not tried on Windows or on GSBWIFI.

### 2026-12-27 18:25 +03:00 - v0.1.12 published
- **Changes:** tag `v0.1.12` on `642c517` (PR #60); the draft was signed with `scripts/sign-release.sh` (first real use) and published after the release run finished green.
- **Verification:** `sha256sum -c checksums.txt` and `gh attestation verify` ok for the six archives (attestation also for `checksums.txt`); `ssh-keygen -Y verify` of the uploaded `checksums.txt.sig` against `release-signers` ok; Linux binary reports v0.1.12; `govulncheck -mode=binary` → no vulnerabilities. Not tried on the real GSBWIFI network.

### 2026-12-27 18:15 +03:00 - Release v0.1.12 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PRs #55-#59); help example uses the `run` component.
- **Verification:** `make verify`, `make staticcheck`, `make vuln` → exit 0. Not tried on the real GSBWIFI network; the live tests stay open in `docs/TODO.md`.

### 2026-12-27 18:06 +03:00 - All documents audited, feature documents completed, continuous checks added
- **Changes:** six new files in `docs/features/` (command line, double-click launch, single instance, status contract, usage history, release verification); wrong or missing statements corrected in both READMEs, `docs/features/`, `docs/NOTES.md`, `docs/STRUCTURE.md`, `docs/TODO.md`; recurring checks in `docs/TODO.md` section 7. Main corrections: log rotation keeps 5 files in total, not 5 old ones; the 24 h update limit holds only for the background check; the CAPTCHA stop after 3 answers and the `quota` action were not described.
- **Verification:** `go test -count=1 ./cmd/...` and `make verify` → exit 0; `make staticcheck`, `make vuln`, `gitleaks detect` → no findings; attestation of the v0.1.11 `checksums.txt` → exit 0. A second agent repeated the check (its three findings fixed); nothing tried on GSBWIFI.

### 2026-12-27 18:02 +03:00 - `once` keeps the status file of a `run` started meanwhile (#57)
- **Root cause:** `once` decided only at its start whether it may write `state.json`, so a `run` started before it finished had its status overwritten.
- **Changes:** `ownedByAnotherRun` in `internal/daemon/state.go` checks again before each write outside `run`; `TestQuotaSessionSuccessRestartsFailureCount` closes the open `webFailures` test item.
- **Verification:** `go test -race -count=1 -run 'Lock|Replace|Stop|Login' ./internal/plugin/ ./internal/cli/` and `go test -count=1 -run QuotaSession ./internal/portal/` → ok. Not tried on GSBWIFI.

### 2026-12-27 17:51 +03:00 - Maintainer signature for releases
- **Changes:** `scripts/sign-release.sh`, public key in `release-signers`, README verification steps; no paid code signing (`docs/ASK.md` D-21).
- **Verification:** `bash -n scripts/sign-release.sh`; sign and verify round trip with a temporary key. Not yet run on a real release.

### 2026-12-27 17:41 +03:00 - Login next to a running `run` shown in `status`
- **Root cause:** next to a live `run`, `once` runs with `SkipStateWrite` to protect the `state.json` of `run`, which also dropped its `login_in_progress`; `check --test-login` never saved it at all.
- **Changes:** each such login announces itself in its own `login-<pid>.json` (`internal/plugin/login_marker.go`), which `status` merges on read; a reaped PID or an age of 5 minutes ends it, and removal is retried briefly for Windows. `state.json` is not written, `schema_version` stays 1. Contract paragraphs in both READMEs updated.
- **Verification:** `make verify`, `make staticcheck` → exit 0; `internal/cli/login_in_progress_test.go` (fails without the fix), `internal/plugin/login_marker_test.go`. Not tried on the real GSBWIFI network.

### 2026-12-27 09:16 +03:00 - v0.1.11 published
- **Changes:** tag `v0.1.11` on `58a1e52` (PR #53); the draft was published after the release run finished green.
- **Verification:** `sha256sum -c checksums.txt` and `gh attestation verify` ok for the six archives (attestation also for `checksums.txt`); Linux binary reports v0.1.11; `govulncheck -mode=binary` → no vulnerabilities. Not tried on the real GSBWIFI network.
