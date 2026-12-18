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

### 2026-12-19 01:20 +03:00 - Tests for self-update error paths and the run loop
- **Changes:** `internal/update/apply_errors_test.go` (bad release JSON, missing assets/checksums, unsafe URL schemes, failed downloads, checksum and archive errors, symlink and missing targets, Windows zip, backup sweep, redirect limits); `internal/cli/cmd_run_loop_test.go` (graceful stop on stop request, `run --replace` takeover, update notifier shutdown, bad flags, `once` keeps a live daemon's status). Coverage: `internal/update` 66% → 86%, `runDaemon` 0% → 78%, `runForeground` 68% → 100%. No production code changed.
- **Verification:** `make verify` → exit 0; new tests pass 10× under `-race`.
### 2026-12-19 01:20 +03:00 - Pinned staticcheck/govulncheck, separate CI jobs, Dependabot
- **Changes:** `make staticcheck` and `make vuln` (3 OS, pinned versions into `.tools/`); `make lint` always runs staticcheck instead of skipping it when not installed; CI runs the same targets as two jobs; `.github/dependabot.yml` for Actions and Go modules.
- **Verification:** `make staticcheck` → exit 0 (linux/windows/darwin). `make vuln` needs `vuln.go.dev`, checked in CI.
### 2026-12-19 01:09 +03:00 - Release v0.1.8 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PR #25).
- **Verification:** `make verify` → exit 0.

### 2026-12-19 01:02 +03:00 - Documentation review
- **Changes:** READMEs, NOTES (revisions, nothing erased), ASK (A-4, D-20, revisions), STRUCTURE, all feature docs, TODO (quota observation done, W-5 already done in wifiSentinel); entries up to 2026-12-11 moved to `docs/archive/todo.done/2026-12.md`.
- **Verification:** every identifier in backticks checked against the code; `go test ./cmd/...` (links, index, dashes) ok; history scan of all refs and of all PR, issue and release texts: no private data (`docs/NOTES.md` section 7).

### 2026-12-19 00:58 +03:00 - Outages in the log, private `logs inspect`
- **Root causes:** the log had no line for the end of an outage; a check cancelled by Ctrl+C was recorded as `disconnected` (seen in the live log of 2026-12-18); `logs inspect --json` kept raw `current_ssid` values although the docs ask people to send it.
- **Changes:** `internal/daemon/outage.go`, `internal/logx/analyze_outages.go`, one finding per check, `reportRedactor` for the report.
- **Verification:** `make verify` → exit 0; on the real 15554-line log: 8 outages, 7m48s in total, 0 readable network names (12 before). The new `connection restored` line is not yet seen on a live network.

### 2026-12-19 00:39 +03:00 - Release v0.1.7 prepared
- **Changes:** versions in `plugin.yaml` and `versioninfo.json`, dated CHANGELOG section (PRs #20-#23).
- **Verification:** `make verify` → exit 0.

### 2026-12-19 00:30 +03:00 - Live check of the login fix, shorter probe, used-up quota
- **Changes:** connectivity probe limit 10 s (`defaultProbeTimeout`), `Your quota is expired.` parsed as 0 MB, "kota bitti" text.
- **Verification:** `make verify` → exit 0. Live on GSBWIFI: 8 logout/login rounds alternating v0.1.6 and main; redirected logins 4/4 at the first attempt, silent network detected in 10 s instead of 20 s.

### 2026-12-17 00:12 +03:00 - Quota forecast and daily summary
- **Changes:** `history.json` (quota samples, 31 days of totals), forecast fields on quota packages, warning once a day, `bugün` / `dün` rows in `status`, `daily summary` log line.
- **Verification:** `make verify` → exit 0; `status` output checked with sample data. Not yet observed over a real day.

### 2026-12-17 00:10 +03:00 - Quieter and more useful log
- **Changes:** Healthy checks write one INFO line instead of four; quota values, safe quota failure reason, `network changed` and `phase=resume` lines added (`internal/daemon/events.go`, `docs/features/logging.md`).
- **Verification:** `make verify` → exit 0; `internal/daemon/log_signal_test.go`.

### 2026-12-16 23:58 +03:00 - Four bugs found in the v0.1.6 live logs
- **Root causes:** (1) the first probe after a login reused the pre-login TCP connection, which GSBWIFI leaves unanswered; (2) `SIGHUP` was not handled; (3) `internal/cli/runtime_portal.go` still set 15 s; (4) quota refresh did not check whether the portal exists on the current network.
- **Changes:** `portal.Login` closes idle connections, `cli.shutdownSignals`, portal package default timeout, `Reachable` before each quota refresh. One test per bug, all failing before the change.
- **Verification:** `make verify` → exit 0; built binary stopped with `SIGHUP` → exit 0, `running: false`. The faster login is not yet measured on the live portal.

### 2026-12-13 03:12 +03:00 - Release v0.1.6 prepared & Windows/security hardening
- **Changes:** Added SHA-256 verified `update --apply` (with redirect HTTPS enforcement, bounded tar/zip extraction, Windows PID-tagged `.old` rotation), Win11 24H2+ omitted-SSID `ErrLocationPermission`, Windows `MoveFileExW` sharing-violation retries, `SafeSSID` C1/BiDi escaping, UTF-8-safe `urlHost` truncation, `notifyUpdates` shutdown wait, and synced all `.md` docs, `plugin.yaml`, `versioninfo.json`, and `CHANGELOG.md` for `v0.1.6`.
- **Verification:** `make verify` (`go vet`, `go test ./...`, `go test -race ./...`, `make build`) → exit 0.

### 2026-12-13 03:00 +03:00 - Portal 20s timeout & live GSBWIFI verification
- **Changes:** Increased `internal/portal/client.go` (`defaultTimeout`, dial, TLS handshake, response header) and `internal/portal/reachable.go` (`reachableTimeout`) to `20s`.
- **Verification:**
  - `make verify` (`go vet`, `go test ./...`, `go test -race ./...`, `make build`) → exit 0.
  - Live on GSBWIFI (Linux): `nmcli --rescan no` 11 ms; `quota --json` + `check --json` confirmed web-session login does not disrupt active internet; multi-URL (`generate_204`, `success.txt`, `connecttest.txt`) verified logged in (`connected`) and logged out (`portal_login_needed`); `logout` → 302 probe / 200 portal root → `once --json` restored (`connected`, `quota_stale: false`); `check --test-login --test-logout` ok → `once --json` restored; `status --json` retained last-known quota after exit.

### 2026-12-13 02:35 +03:00 - wifiSentinel parity & hardening sprint
- **Changes:**
  - `netinfo`: forced `LC_ALL=C`/`LANG=C`, added Linux `iw dev <iface> link` fallback, dynamic macOS `networksetup -listallhardwareports` detection, and `PATH`-injected fake-tool tests.
  - `logx`, `daemon`, `plugin`: added `SafeSSID` + `StripANSI`, path-username regex redaction, `urlHost` `<0x20`/`0x7f`/`ReplacementChar`/64-char hardening, `untrusted_fields` in `status --json`, and additive metadata in `paths --json`.
  - `portal`, `cli`, `CI`: added `portalMarkers` fallback on custom `200 OK` probes, healthy-only `notifyUpdates` gating, `--replace` on interactive launch, `windows/arm64` build, 3-OS `-race -count=1`, CI `-trimpath` binary leak check, and 2h simulated-clock daemon test (`long_horizon_test.go`).
- **Verification:** `make verify` (`go vet`, `go test ./...`, `go test -race ./...`, `make build`) → exit 0.

### 2026-12-12 23:50 +03:00 - Release v0.1.5 prepared
- **Changes:** `CHANGELOG.md` Unreleased -> `v0.1.5`, `plugin.yaml` and `cmd/gsbwifi-alive/versioninfo.json` 0.1.5. Release approved by Mefamex.
- **Verification:** `make verify` exit 0; `gitleaks detect --log-opts=--all` no leaks; personal path scan 0 matches.

### 2026-12-12 23:40 +03:00 - Login when the probe is silent but the portal answers
- **Root cause:** `daemon.Cycle` returned on any probe error, so a network that drops HTTP after logout (timeout, no redirect) never reached `login`; `run` and `once` share this path, `check --test-login` calls `Portal.Login` directly and was not affected.
- **Changes:** `internal/portal/reachable.go`, `internal/daemon/silent_portal.go`, `cycle.go`; `CheckInternet` with several URLs reports `timeout` only when all of them timed out.
- **Verification:** `make verify` → exit 0; live on GSBWIFI (Linux): `logout` → probe timeout, portal 200 → `once` exit 0, `connected`, probe 204 again. `run` was not exercised live; it shares `Cycle` and has an offline test.

### 2026-12-12 21:20 +03:00 - Release v0.1.4 prepared
- **Changes:** `CHANGELOG.md` Unreleased -> `v0.1.4`, `plugin.yaml` 0.1.4, `cmd/gsbwifi-alive/versioninfo.json` 0.1.4; annotated tag `v0.1.4` pushed; GoReleaser draft reviewed and published.
- **Verification:** `make verify` exit 0; GitHub Actions `release` workflow success; `gh release view v0.1.4` `isDraft: false`.

### 2026-12-12 21:15 +03:00 - V-4 alias cleanup (N-1) & optional Windows .env ACL hardening
- **Changes:**
  - Removed deprecated V-4 hidden flags (`--tc-kimlik`, `--kimlik`, `--sifre`) from `settings set` and cleaned `settings` usage output (`--tc`, `--password-stdin`, `--password` last).
  - Added `internal/fsutil/acl{,_windows,_other}.go` (`ICACLSArgs`, `HardenPrivateFileACL`) and `settings set --harden-acl` to optionally apply `icacls <env> /inheritance:r /grant:r "%USERNAME%:R,W"` on Windows (and `0600` on POSIX) without invoking a shell.
  - Updated `docs/TODO.md`, `docs/features/settings.md`, `docs/STRUCTURE.md`, `CHANGELOG.md`, `README.md`, and `README.tr.md`.
- **Verification:** `make verify` (`gofmt`, `go vet`, `go test ./...`, `go test -race ./...`, `make build`) + `GOOS=windows GOARCH=amd64 go build ./...` → exit 0.

### 2026-12-12 20:50 +03:00 - PRs #10/#11/#12/#15/#16 merged + log-driven fixes
- **Changes:**
  - Merged contributor PRs #16 (EndSession web-session fallback), #12 (`portal.test_urls` multi-URL connectivity check), #10 (`settings set <key> <val>`, `settings keys`, `settings show --json/--defaults`), #11 (`open`, `version --json/--check`, edit-distance suggestions), and #15 (`logs export --level`, `doctor` alias).
  - Fixed 3 bugs observed in live Linux logs (`~/.local/state/gsbwifi-alive/logs/gsbwifi-alive.log`):
    1. `internal/netinfo/ssid_linux.go`: added `--rescan no` to `nmcli dev wifi list` (cuts SSID lookup from ~4s active scan to ~10ms).
    2. `internal/daemon/portal_steps.go`: added bounded post-login `verify()` retries (3 attempts, 4s per-attempt timeout, 1s delay) so brief GSBWIFI NAT activation latency no longer causes false `login_failed` + 2m backoff + empty `last_login_at`.
    3. `internal/update/semver.go`: recognized `git describe` post-release suffixes (`-N-gHASH[-dirty]`, `-dirty`) so dev builds ahead of a tag do not falsely log `update available` for the older tag.
  - Split `internal/config/edit.go` into `edit.go` + `edit_keys.go` and wired `portal.test_urls` preservation/editing into `SetConfigKey`, `EditableKeys`, and `settings show --json`.
- **Verification:** `make verify` (`gofmt`, `go vet`, `go test ./...`, `go test -race ./...`, `make build`) → exit 0.
