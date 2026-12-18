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

### 2026-12-11 03:49 +03:00 - Cross-platform binary & launcher metadata
- **Changes:** added `internal/cli/buildmeta.go` (rich `--version` output with commit, build date, Go runtime, author, website `https://mefamex.com`, repo, MIT license), enriched `cmd/gsbwifi-alive/versioninfo.json` and `launchers/gsbwifi-alive.desktop`, and wired `buildCommit`/`buildDate` ldflags into `Makefile` and `.goreleaser.yaml`.
- **Verification:** `make verify`, `./gsbwifi-alive --version`, `goversioninfo@v1.4.0` + `GOOS=windows GOARCH=amd64 go build` PE check ok.

### 2026-12-11 03:39 +03:00 - Release v0.1.3 published
- **Changes:** tagged `v0.1.3` on `4b5008f`, pushed tag, verified GoReleaser workflow (`48683253925`) and all 6 release assets (`checksums.txt`, linux/darwin amd64+arm64, windows amd64), published draft release, and removed the release item from `docs/TODO.md`.
- **Verification:** `make verify` (vet, tests, `-race`, build) ok; GitHub Actions `release` workflow `48683253925` success; `gh release view v0.1.3` `isDraft: false`.

### 2026-12-11 03:35 +03:00 - Older Python implementation removed (Q-2)
- **Changes:** the local `python-GSBwifi-alive` folder (no commits, no GitHub repository) moved to the trash; Q-2 closed as D-19; TODO machine-leftovers item removed; NOTES and `keep-alive.md` reworded. Legacy Python-style flags in the CLI are kept.
- **Root Cause / Problem:** Mefamex: "bunu repodan da silebilirsin bilgisayarimdan da".
- **Verification:** `gh repo view Mefamex/python-GSBwifi-alive` -> not found; folder gone from disk; `go test -count=1 ./cmd/...` (docs checks) ok.

### 2026-12-11 02:52-03:25 +03:00 - WhatsApp decisions: launchers, credential re-ask, quota gap, v0.1.3 prepared
- **Changes (all on `main`):**
  - `04c0f51` A-1: launchers keep calling the binary without `run` (no arguments already means setup + foreground `run`).
  - `c054e51` double-click window asks for T.C. Kimlik No and password again when the portal rejects them (`cmd_launch_reask.go`); not when they come from environment variables; at most 3 tries, not repeated after the user gives up.
  - `236fbd0` one trial portal login right after first setup (`cmd_launch_setup_check.go`); rejected -> ask again, unreachable portal -> say so and continue.
  - `fc8fab7` then `929a60e` quota refresh 5 min -> 15 min -> random 15-30 min (`plugin.QuotaRefreshMin`/`QuotaRefreshMax`); stale after 30 min.
  - `293094e` `CHANGELOG.md` Unreleased -> `v0.1.3`, `plugin.yaml` 0.1.3. Tag not pushed yet (see `docs/TODO.md`).
  - Local only: old `dist/` outputs and root binary moved to the trash (generated, untracked).
- **Root Cause / Problem:** Mefamex's WhatsApp answers (`docs/ASKED/credential-reask.md`, `docs/ASKED/portal-quota.md`): end users must never need a command after a wrong password; fewer and less regular portal logins.
- **Verification:** per commit `gofmt -l .` (empty), `go vet` + `staticcheck` for linux/windows/darwin, `go test -race -count=1 ./...`; new tests: re-ask flow, setup check (4 cases), quota gap range + chosen gap; CI green on every push; `gitleaks detect --log-opts=--all` no leaks, history path scan 0 hits.

### 2026-12-11 - Feedback report items closed (moved from `docs/TODO.md` section 7)
- **Item -> commit:** G-4 `ab33675`; M-5 `ad006fa`; M-6 `c21c031`; M-7 `ac84f93`; M-8 `3ce151d`; M-9 `1322d96`; M-10 `eb7c0db` + `7f343ef` (terminal checks in one file); M-11 `7f343ef`; M-12 `bfe1a40`; P-4 `eb7c0db`; X-6 `25a86b6` + `fbd520c`; X-4 `41e8b92`; X-3 `d2a6df6`; T-3/T-10/T-11 `725730d`; T-4..T-8 (incl. T-5) `fc5cc9c`; T-9/T-12 `8738930`; T-13 `8b88f1e`; H-1/H-3 `0fab0c4`; H-2 `5fb99a0`; N-2/N-5/N-6 `fbd520c`; P-2/P-3 `76fe493`.
- **Still open there:** N-1 (after the next release), W-5 (wifiSentinel repo).
- **Verification:** each commit's checks are in its own entry below; `git log --oneline` shows every hash above on `main`.

### 2026-12-11 03:00 +03:00 - Q-1b: service text removed, launchers fail readably
- **Changes (all on `main`):**
  - `README.md` / `README.tr.md`: "Service" and "Servis olarak çalıştırma" sections replaced by "While it runs" / "Çalışırken"; quick start says no service or autostart is installed.
  - `internal/cli/cmd_launch.go`: first-run banner no longer points at the service docs; states that nothing is installed and the window is the switch.
  - `internal/cli/usage.go`: `run` described as foreground; `internal/cli/app.go` legacy `--daemon/-d` help no longer promises background execution.
  - `launchers/*`: missing or non-executable binary now prints a Turkish message with the OS-specific fix instead of a raw shell/Windows error; Windows launcher titles the window and names `gsbwifi-alive.exe` when absent.
  - Docs: `docs/ASKED/no-os-service.md` (new history entry), `docs/ASK.md` A-2, `docs/NOTES.md` product rule.
- **Root Cause / Problem:** the README still offered a service recipe that contradicts Mefamex's visible-process rule, and a missing binary produced an unreadable first-run error.
- **Verification:** `gofmt -l .` (empty), `go vet ./...`, `go test ./...` pass; `sh -n` on both shell launchers; launcher missing-binary path run in an empty temp dir prints the Turkish message and exits 1.

### 2026-12-11 00:37-02:50 +03:00 - Template conformance, hygiene, naming, single release path
- **Changes (all on `main`):**
  - `725730d` T-3/T-10/T-11 `docs/features/` (5 feature docs + index), `docs/ASKED/` (3 decisions), `NOTES.local.example.md`, `*.local` ignore, template links.
  - `fc5cc9c` T-4..T-8 template rule blocks in TODO, TODO.DONE, NOTES, STRUCTURE, CHANGELOG.
  - `8738930` T-9/T-12 pre-push `make verify`, pre-commit blocks `*.local` + runs gitleaks; `make help` default (`LC_ALL=C` for Turkish locale).
  - `5fb99a0` H-2 `plan.md` -> `docs/archive/plan-2026-12-08.md`.
  - `8b88f1e` T-13 docs integrity tests (long dash, relative links, template link, feature index, Decided Gate).
  - `0fab0c4` H-1 full-history scan clean, H-3 tag rule.
  - `fbd520c` N-2/N-5/N-6 naming decisions, X-6 version variable kept.
  - `76fe493` P-3 GoReleaser single path with per-OS launchers, tag-triggered draft release workflow; `scripts/build.sh` removed.
- **Root Cause / Problem:** remaining template (T-*), hygiene (H-*), naming (N-*) and release-path (P-3) items of the 2026-12-09 feedback report.
- **Verification:** `make verify` (pre-push hook) on every push -> all packages ok; `goreleaser check` ok; `goreleaser release --snapshot --clean` -> 5 archives, each with its launcher, binary reports `v0.1.2-SNAPSHOT-...`; history scan + `gitleaks detect --log-opts=--all` -> no leaks.

### 2026-12-11 00:21-00:28 +03:00 - X-4 note, LOGGING codes, `internal/cli` grouping
- **Changes:** `17324b1` kept the open part of X-4 in TODO before the feedback report was deleted; `41e8b92` `login_failed` and quota errors in `docs/LOGGING.md`, README note that a Turkish `target_ssid` may not match on Windows (CP857); `7f343ef` `internal/cli` files grouped by prefix (`cmd_*`, `settings_*`, `runtime*`, `terminal*`, `output*`, `usage*`), terminal detection in one file (M-10, M-11), pure move.
- **Verification:** `gofmt -l .` empty, `go vet` 3 OS, `go test -race -count=1 ./...`, `staticcheck` 3 OS; move checked by comparing sorted non-import lines.

### 2026-12-11 00:20 +03:00 - Quota and End Session committed
- **Changes:** the 2026-12-09 OpenCode work from the main checkout moved onto `main`: `portal.EndSession`, `portal.Quota`, `quota` command, persistent quota in status/check (5-minute refresh while `run` is open). `portal/quota.go` and `portal/end_session.go` split under 250 lines (pure move); web-session 403 now `login_failed` like `Login`; README `quota` + `update` docs.
- **Verification:** `gofmt -l .` empty, `go vet` linux/windows/darwin, `go test -race -count=1 ./...`, `staticcheck` 3 OS; split checked as pure move.

### 2026-12-09 (evening) - Feedback backlog, issues #1-#6, update check, file splits
- **Changes (all on `main`, CI green on linux/windows/macos):**
  - `9d1d438` CI tests portable on Windows/macOS.
  - `089fa3a` (#1), `267c365` (#2) community PRs squash-merged with Mefamex's approval.
  - `0c2e462` x/sys v0.44.0, Go 1.25 minimum, govulncheck job (#6); `4e2fb0f` govulncheck on stable Go.
  - `883bfef` run.lock as OS file lock (#5); `11923e2` keep run.lock on release (inode race reported in #5).
  - `90f98e0` `login_failed` code + captive 200 classification (#3, #4).
  - `ab33675` G-4 credentials as `logx.Secret`; `ad006fa` M-5 single `.env` parser.
  - `a7404de` `update` command + background release notice.
  - `c21c031` M-6, `ac84f93` M-7, `3ce151d` M-8, `1322d96` M-9 pure-move splits.
  - `eb7c0db` M-10 (partial) dead code + P-4 staticcheck in CI; `25a86b6` X-6 (partial) version source; `bfe1a40` M-12 250-line guard test.
- **Root Cause / Problem:** remaining Orta/Düşük items of the 2026-12-09 feedback report; issues #3-#6 opened by a contributor (the reporter verified #5 on Windows 11 with real processes and #6 with govulncheck on `main`).
- **Verification:** per commit `gofmt -l .` (empty), `go vet ./...` with `GOOS=linux|windows|darwin`, `go test -race -count=1 ./...`, `staticcheck ./...` (3 OS); splits additionally checked as pure moves by comparing sorted non-import lines of old vs new files (identical).
- **Not done:** live GSBWIFI test, quota/End Session commit (see `docs/TODO.md` Active Sprint).

### 2026-12-09 (evening) - Live portal findings, quota and End Session
- **Changes:** implemented by OpenCode in the main checkout, left uncommitted when the session hit its context limit at 22:10.
- **Findings (live, with Mefamex's credentials entered by Mefamex in the terminal):** `/logout` only ends the web session; the internet session ends only with the portal's End Session button; quota lives in the "Kota Bilgileri" tab. Details in `docs/NOTES.md`.
- **Verification:** local `httptest` only; live test postponed to a session with Mefamex.

### 2026-12-09 - Diagnostic logging expansion + `logs inspect`
- **Changes:** `internal/daemon`, `internal/cli`, `internal/logx`, `internal/portal`, `docs/LOGGING`, tests; cycle phase/duration/error/reason correlation; run/once/check/logout lifecycle; `logs inspect`; safe scrub; recommendations; rotated logs; JSON/filtering.
- **Root Cause / Problem:** Friend/support logs needed precise problem localization and safe diagnosis.
- **Verification:** `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`, `gofmt`; `logs inspect` human/JSON/filter/secret tests.

### 2026-12-09 02:31 +03:00 - Modular CLI + launchers + conventions + verification
- **Changes:** Split `cmd/gsbwifi-alive` into thin `main.go` + `internal/cli` command/config/dotenv/logging/pause/usage packages; added modularization test; added structured-log sensitive-key redaction; added `renameReplace` atomic replacement incl. Windows `MoveFileExW`; atomic `config.yaml`; expanded `settings`/`config` scenarios + `settings set` aliases + log-level validation; added `launchers/` Windows `.cmd`, macOS `.command`, Linux `.desktop` + shell; added `scripts/build.sh`, `make dist`; added `.gitattributes`, `CHANGELOG`, `docs/`.
- **Root Cause / Problem:** `cmd/gsbwifi-alive/main.go` had grown into a monolith; configuration UX and double-click launcher needs across platforms; repo hygiene/release checklist.
- **Verification:** `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `gofmt`, `CGO_ENABLED=0` 5-target cross-builds, `VERSION=0.1.1 sh scripts/build.sh`, `sha256sum -c checksums.txt`, launcher syntax checks, `.githooks/pre-commit`, `gh` publish checks. *(Final results recorded in release report; live GSBWIFI + external integrations not available.)*
