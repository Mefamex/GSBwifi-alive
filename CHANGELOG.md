# CHANGELOG - gsbwifi-alive

> **Recording Rules:**  
> 1. **Written for Readers:** Answers *"what changed and how does it affect me?"* Not a raw git log dump-group related commits into concise bullets.  
> 2. **Reverse Chronological:** Always prepend the latest entry at the **top**.  
> 3. **Heading Format:** `## YYYY-MM-DD | summary title` (or `## YYYY-MM-DD | v1.2.0 | summary title` for releases).  
> 4. **Bullet Format:** `- **short label :** description` (no tables; indent sub-bullets by one level if needed).  
> 5. **Call Out Key Impacts:** Clearly label `Removed`, `Renamed`, `Security`, or `Breaking Change` in the bullet label.  
> 6. **Difference from `TODO.DONE.md`:** [`docs/TODO.DONE.md`](./docs/TODO.DONE.md) is the engineering log (task + root cause + verification command); CHANGELOG summarizes only user-facing outcomes.  
> 7. **Unreleased (optional):** Keep an `## Unreleased` heading at the top and rename it with date + version on release.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

## Unreleased

### Fixed

- **`logs inspect` with no log file :** default `logs inspect` now reports `(henüz log dosyası yok)` (or empty JSON with `--json`) instead of an empty report; an explicit missing `--file` exits with 1.
- **Update failure logging :** `phase=update_apply` logs a safe classified `reason` instead of raw error text.
- **`settings set` YAML comments :** updating a key in an existing `config.yaml` preserves comments and key order.
- **Invalid setting errors :** invalid `--log-level`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_UPDATE_CHECK` and `GSBWIFI_AUTO_UPDATE` values now return Turkish errors with a fixing command.
- **Ineffective login diagnostics :** `reason=login_not_effective` now logs path-only `redirect_path` and `location_path` (no query, fragment, host or credentials).
- **Security and privacy hardening :** interactive setup now forwards `--config`; `stop`/`--replace` prevents update handoff; escaped Windows user paths (`C:\\Users\\...`) and `slog.KindAny` values are redacted; `cycle_finished` SSIDs are sanitized/escaped via `logx.SafeSSID`; rollback logs use classified `reason` tokens.
- **Portal and Windows resilience :** `EndSessionWithCredentials` checks 403 bodies for CAPTCHA instead of marking credentials invalid; transient quota login loops no longer suspend quota logins; uppercase Turkish quota labels match via `fold()`; `LockFree` avoids TOCTOU; Windows `ProcessAlive` handles `ERROR_ACCESS_DENIED` and exit codes; zip exports and binary swaps use atomic `fsutil.RenameReplace`; log rotation reopens on rename error; CAPTCHA backoff no longer sticks while connected; clock-backward jumps are handled across timers; `.env` supports inline comments after quoted values; remaining config errors are Turkish with fix commands.
- **Security and launcher hardening :** update downloads pin allowed GitHub hosts/HTTPS default port, reject userinfo/duplicate checksums/`-dirty` or `+meta` releases, cap candidate output, and gate `GSBWIFI_UPDATE_URL` behind `gsbwifi_testupdate`; portal redirects require same HTTPS origin without userinfo; regular-file bounded reads (`fsutil.ReadFileBounded`) and `O_NOFOLLOW` protect config/state/lock reads; `check_interval` is capped at 86400s with overflow-safe backoff; PID/history/stale-status/supervisor/open/StripANSI edge cases are hardened; launchers and CI/release workflows are tightened (`persist-credentials: false`, `concurrency`, no `go mod tidy` hook).

## 2026-12-31 | v0.1.15 | Automatic update and first-run polish

### Added

- **Automatic update :** while `run` is open and connected, a new release installs itself 72 hours after it was first seen and the program restarts in the same window. If the new version fails within 90 seconds, the previous one comes back. On by default; turn it off with `gsbwifi-alive settings set auto_update false`. Versions up to v0.1.14 must be updated by hand once.
- **`self-test` command :** checks the program offline without touching your settings; also used before an update is installed.
- **Password entry :** every typed character shows as `*`, and Backspace erases it.
- **NerveDispatch settings :** `plugin.yaml` declares `settings_cmd`, so `nerve plugins settings gsbwifi-alive` shows the configuration.

### Removed

- **Maintainer signature :** releases from v0.1.15 no longer carry `checksums.txt.sig`. Downloads can still be checked with the SHA-256 in `checksums.txt` and the GitHub build attestation.

### Security

- **What an update checks :** the archive's SHA-256 and the new version's own `self-test`. Someone who took over the GitHub account could publish a release that installs itself after 72 hours; `auto_update` set to `false` turns the automatic install off.

### Fixed

- **First-run window :** the "sonraki adım: gsbwifi-alive once" line no longer appears before `run` starts by itself.
- **Quota warnings in the run window :** shown once, in Turkish; package names and dates lost their extra quotes.
- **`logs inspect` :** quota refreshes skipped away from GSBWIFI are no longer listed as problems.
- **`status` :** no process number is shown when nothing is running.
- **READMEs :** describe the SmartScreen window Windows shows before you are logged in.

## 2026-12-28 | v0.1.14 | Readable console warnings, status and bundle fixes

### Fixed

- **`status` after a killed `run` :** it no longer reports `running: true` when the old process number now belongs to another program; only the holder of the run lock counts.

### Changed

- **Support bundle :** `summary.txt` no longer repeats the whole log; the log files stay under `logs/`.
- **Console output :** warnings and errors on screen are shorter and easier to read: one value per line, without the fields that only the log file needs. The log file is unchanged.

## 2026-12-28 | v0.1.13 | stop command and T.C. number on stdin

### Added

- **`stop` command :** `gsbwifi-alive stop` ends a running `run` from another terminal or a tool, the same way Ctrl+C does. Exit code 6 means nothing was running.
- **`settings set --tc-stdin` :** the T.C. number can be given on stdin, so it no longer shows up in the process list. A UTF-8 BOM in front of piped input is skipped. With `--password-stdin` the first line is the number and the second the password. `--tc` still works.

### Fixed

- **Double-click window after a rejected password :** Ctrl+C and `stop` now end it while it is asking again.

## 2026-12-27 | v0.1.12 | Signed checksums and login state

### Added

- **Signed checksums :** releases from v0.1.12 carry `checksums.txt.sig`, the maintainer's SSH signature; the public key is in `release-signers` (see the README). No paid code-signing certificate, so Windows and macOS warnings remain.

### Fixed

- **Help and settings template :** `logout` help no longer calls it a test, the main help lists `config keys`, and the file written by `settings init` shows the optional `test_urls` setting.
- **Login next to a running `run` was invisible :** while `run` was open, `status` did not show a login made by `once` (the `login-now` action) or `check --test-login`, so a Wi-Fi switcher could change networks in the middle of it. `status` and `status --json` now report `login_in_progress` until that login ends; if the command is killed, until the system has reaped its process, at most 5 minutes. During the login `last_error` is empty and `details.internet_online` and `details.stale` are `false`. The data saved by `run` is not touched and no JSON field is added or removed.
- **`once` overwrote the status of a new `run`:** when `run` was started while `once` (the `login-now` action) was still working, `once` replaced the saved status of that `run` with its own, so `status` could report `running: false` until the next check. The status of a running `run` is kept now.

## 2026-12-27 | v0.1.11 | A rejected password is explained

### Added

- **Rejected password explained :** when the portal refuses the saved password during a quota refresh while the internet still works, `status`, `check` and `quota` now say in plain words that a dropped connection may not come back, and how to save a new password. The `run` window shows the same notice at once and then at most once a day while the problem lasts. A CAPTCHA request on the quota login is explained too. The JSON fields are unchanged.

### Fixed

- **Old quota error after a login :** a verified portal login now clears a saved `invalid_credentials` or `captcha_required` in `quota_error` at once instead of at the next quota refresh.

## 2026-12-22 | v0.1.10 | Rejected credentials are not resent, verifiable downloads

### Added

- **Verifiable downloads :** release archives and `checksums.txt` carry GitHub build provenance from this release on. Check one with `gh attestation verify <file> --repo Mefamex/GSBwifi-alive`. This is not code signing and does not remove SmartScreen or Gatekeeper warnings.
- **Quota page problems in the log :** a quota page the program cannot read now logs `reason=quota_page_unrecognized`, and `logs inspect` gives advice for it.

### Fixed

- **Rejected credentials resent by the quota refresh :** `run` no longer sends rejected credentials again with every quota refresh. Quota logins stop after a rejection, after 3 CAPTCHA challenges in a row, or while automatic login is stopped, and resume when the credentials change; the quota is still read when the portal shows it without a login. Empty credentials are never sent, a configuration that cannot be loaded no longer clears a stopped login, and a temporary portal error no longer drops the kept portal session.
- **"Unlimited" quota read as used up :** only known used-up sentences count as 0 MB now; "Unlimited quota", "Sınırsız kota" and any other unknown text are reported as an unreadable quota page instead.

## 2026-12-19 | v0.1.9 | Built with current Go, updated dependencies

### Added

- **Fewer portal logins for quota :** when a quota refresh had to log in to the portal, the next ones in the same `run` reuse that web session (cookie) and log in again only when it has expired. The cookie stays in memory only. The log shows which happened (`web_session`).

### Security

- **Release binaries built with current Go :** releases up to v0.1.8 were built with Go 1.25.0 and lacked the security fixes made to its standard library since then (TLS, certificates, HTTP). Releases are now built with the newest stable Go.

### Changed

- **macOS 13 or later :** the current Go version no longer supports macOS 12 and older.
- **Minimum Go 1.26 :** only for building from source.
- **Dependencies :** `golang.org/x/term` v0.49.0, `golang.org/x/sys` v0.51.0; the archived `gopkg.in/yaml.v3` is replaced by its maintained continuation `go.yaml.in/yaml/v3` v3.0.6. Settings files are read and written as before.

## 2026-12-19 | v0.1.8 | Outages in the log, private log reports

### Added

- **Outage end in the log :** when the internet is back, `run` writes one line (`connection restored`) with the start, the duration and the number of failed checks.
- **Outage list in `logs inspect` :** start, end, duration and first error of every outage, also for logs written by older versions (`outages` in `--json`).

### Fixed

- **False outage on exit :** stopping `run` in the middle of a check was recorded as a lost connection in `status` and in the daily summary. The last real result is kept now.

### Changed

- **Shorter `logs inspect` :** the lines of one failed check are shown as one problem instead of three or four, stopping the program is no longer listed as a problem, and quota warnings have their own advice.
- **Help text :** `help settings` works, and `help` describes `logout` and `update --apply` correctly.
- **Docs :** both READMEs cover the quota forecast, the daily summary, `history.json`, every `last_error` value and (Turkish) the exit codes.

### Security

- **Wi-Fi names in `logs inspect --json` :** the report people are asked to send contained the names of their networks. Names, user folders and addresses are replaced with codes now.

## 2026-12-19 | v0.1.7 | Faster login, quota forecast, and a quieter log

### Added

- **Quota forecast :** `status`, `quota` and the `run` window show the average daily use and warn when the quota is expected to run out before its renewal. It needs `run` to have collected at least 12 hours of data. `status --json` and `quota --json` gain the optional fields `daily_usage_mb` and `estimated_empty_at`.
- **Daily summary :** `status` shows today and yesterday: outages, offline time, logins and quota used. The finished day is also written to the log (`daily summary`). Data stays on the computer in `history.json` (31 days).

### Fixed

- **About 5 seconds faster login :** the first check after a login reused a connection opened before it, which GSBWIFI no longer answers, so every redirected login waited for a timeout. That connection is now closed after the login.
- **Closing the terminal window :** `run` now stops cleanly (`running: false` in `status --json`, a `daemon stopped` log line). `nohup` still keeps it running.
- **20 s portal timeout :** v0.1.6 announced 20 s, but the commands still used 15 s. The internet check itself now waits at most 10 s, so a login on a network that stays silent starts sooner.
- **Used-up quota :** when a package is used up the portal shows a sentence instead of a number and every quota read failed. It now counts as 0 MB, and `status`, `quota` and the `run` window say "kota bitti" with the renewal date.
- **No quota login on other networks :** on a phone hotspot or another network `run` no longer tries to read the GSBWIFI quota; the last known values stay and are marked stale.
- **Network names in shared logs :** `logs export` hid only the current and the target Wi-Fi name; names of networks used earlier stayed readable. All of them are hidden now.

### Changed

- **Quieter log :** a healthy check writes one line instead of four; the other three are still written with `log_level: debug`. Checks with a problem keep all their lines. The same disk space now covers a much longer period.
- **More useful log :** remaining quota (`remaining_mb`), the real reason of a failed quota read, Wi-Fi network changes (`network changed`) and late checks after sleep (`phase=resume`) are logged.

## 2026-12-13 | v0.1.6 | Self-update, Windows hardening, 20s timeout, and log safety

### Added

- **Cooperative `run --replace` (#19) :** `gsbwifi-alive run --replace` gracefully stops a verified running instance via `.meta` / `.stop` handoff (no hard kill; fails closed on timeout or unverified locks) and takes over the session; interactive launcher launches now pass `--replace` so reopening a window replaces the active session cleanly.
- **OS Wi-Fi detection & JSON contract metadata :** `netinfo` now forces `LC_ALL=C`/`LANG=C`, adds a Linux `iw` link fallback, dynamically detects macOS Wi-Fi interfaces, and detects Windows 11 24H2+ omitted-SSID location permission blocks; `paths --json` adds `schema_version`, `app`, `version`, `os`, `arch`, and `lock_file`; `status --json` adds `details.untrusted_fields`.
- **Verified self-update (`update --apply`) :** `gsbwifi-alive update --apply` downloads the matching release archive over HTTPS (enforcing HTTPS on redirects), verifies its SHA-256 digest against `checksums.txt` from the same release, and atomically replaces the executable (`update` without `--apply` remains notify-only).

### Fixed

- **Log export & `run` stdout race (#17) :** eliminated a concurrent `stdout` data race in `run`, kept the active log file first in budget when exporting large log histories, fixed UTF-8 preview truncation, and added Windows `USERNAME` redaction.
- **Multi-adapter SSID, password placeholders, and `GSBWIFI_CONFIG` (#18) :** skipped disconnected/virtual adapters ahead of the active Wi-Fi interface in `netsh` parsing, stopped rejecting real passwords containing `<` or `xxx`, respected `GSBWIFI_CONFIG` in `update`/`version`, and omitted empty top-level portal fields in `settings set`.
- **Log safety, custom probe detection, non-TTY `run`, and update gating :** added `SafeSSID` quoting/escaping (including C1/BiDi runes), stripped ANSI sequences and `/home`/`/Users`/`C:\Users` path usernames on `logs export`, sanitized `location_host` control characters and UTF-8-safe length, scanned unknown `200 OK` probe bodies for captive portal markers, guarded a nil `onCycle` panic when `run` stdout is non-TTY, and gated background `run` update checks on healthy connectivity.
- **20s GSBWIFI portal timeout & Windows atomic replace :** increased default portal HTTP, dial, TLS handshake, response header, and silent-probe reachability timeouts to `20s`, and added brief sharing-violation retries on Windows `MoveFileExW`.

## 2026-12-12 | v0.1.5 | Automatic login when the network goes silent

### Fixed

- **No login when GSBWIFI goes silent after a logout :** sometimes the network does not redirect HTTP probes to the portal, they just time out. `run` and `once` then reported `disconnected` / `timeout` and never logged in. Now, when every probe times out but the portal host itself answers over HTTPS, they log in as usual. If the portal is not reachable nothing is sent. Rejected credentials still stop automatic login and CAPTCHA still backs off; after 3 silent-probe logins in a row that do not bring the internet back, `run` tries again at most every 15 minutes. Verified on the live GSBWIFI portal with `once` (2026-12-12, Linux).

## 2026-12-12 | v0.1.4 | Logout fallback, multi-URL check, settings editing, log-driven fixes

> **Note:** the `logout` web-session fallback and `portal.test_urls` are verified with offline tests; please report anything odd on the live GSBWIFI portal with `gsbwifi-alive logs export --level strict --yes` in an issue.

### Added

- **Web-session login fallback for `logout` (#16) :** `EndSessionWithCredentials` checks `/index.html` without logging in first, then falls back to `webSessionLogin` (`JSESSIONID`) when credentials are available so `logout` and `check --test-logout` still work when the portal binds sessions to a cookie.
- **Multi-URL connectivity check (#12) :** `portal.test_urls` (and `GSBWIFI_TEST_URLS`) probes multiple endpoints (`generate_204`, `success.txt`, `connecttest.txt`) with per-URL body expectations so a whitelisted 204 endpoint cannot mask a logged-out portal.
- **CLI settings editing and JSON output (#10) :** `settings set <key> <value>` / `<key>=<value>` atomically edits non-secret `config.yaml` keys (including `portal.test_urls`) while keeping secrets strictly in `.env`; added `settings keys [--json]` and `settings show --json` / `--defaults`.
- **Daily CLI ergonomics (#11, #15) :** added `open [config|logs|state]`, `version --json` / `--check`, `logs export --level standard|strict`, `doctor` alias for `check`, missing `quota`/`open` entries in `help`, and Damerau-Levenshtein command suggestions.
- **Optional `.env` ACL hardening :** added `settings set --harden-acl` to automatically restrict `.env` permissions to the current user (`icacls /inheritance:r /grant:r "%USERNAME%:R,W"` on Windows, `0600` on POSIX).

### Changed

- **Removed deprecated `settings set` flag aliases (N-1 / V-4) :** removed `--tc-kimlik`, `--kimlik`, and `--sifre`; use `--tc` and `--password-stdin` (or `--password`).

### Fixed

- **Linux SSID lookup latency :** `nmcli dev wifi list --rescan no` avoids triggering a 3-4 s active Wi-Fi scan on every keep-alive cycle (~10 ms).
- **Post-login verification timeouts :** `daemon.verify()` retries up to 3 times with a short per-attempt timeout (4 s) and 1 s pause so brief portal NAT activation delays no longer trigger false `login_failed` backoff or leave `last_login_at` empty.
- **False `update available` on `git describe` builds :** post-release suffixes (`-N-gHASH`, `-dirty`) are no longer treated as pre-releases older than their base tag.

## 2026-12-11 | v0.1.3 | Quota, End Session logout, easier first run

> **Note:** `quota`, persistent quota and the End Session `logout` are new and not yet tested on the live GSBWIFI portal. Please report anything odd with `gsbwifi-alive logs --export` in an issue.

### Added

- **`quota` command :** `gsbwifi-alive quota` (and `--json`) reads the portal's "Kota Bilgileri" tab: both packages (`Sosyal Media`, `Toplam`) with total and remaining MB as numbers, start/end date and remaining time as raw text. Read-only; personal data on that page is never printed. Also a `quota` action in `plugin.yaml`.
- **Persistent quota :** while `run` is open the quota is refreshed at a random 15-30 minute interval (each refresh is a portal web login); `status`, `status --json` and `check` show it from additive `details` fields (`quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`); `schema_version` stays 1; last known values survive failures and restarts.
- **`update` command :** `gsbwifi-alive update` (and `--json`) checks GitHub Releases for a newer version. It only reports, it never downloads. At most one request per 24 hours (cached in the state dir); network errors and captive-portal pages are ignored silently. While `run` is active it checks 2 minutes after start and then every 6 hours, printing one notice per new version. Disable with `update_check: false` or `GSBWIFI_UPDATE_CHECK=false` (also in `plugin.yaml`).
- **`login_failed` error code :** an unrecognized 200 response or a 403 after login is now `login_failed` (reason `unrecognized_login_response`) instead of `invalid_credentials`, so automatic login is not stopped for a response that is not a real password rejection (#3, #4).

### Changed

- **Wrong password in the double-click window :** when the portal rejects the T.C. Kimlik No or password, the window now asks for them again and continues; no command needs to be typed. Right after first setup the credentials are also tried once on the portal, so a wrong password is caught at once. `run` from a terminal or NerveDispatch is unchanged.
- **Removed: service recipe in the docs :** the README (English and Turkish) no longer explains `systemd` / launchd / Task Scheduler setups. It now says one thing plainly: the program works only while its terminal window is open; closing it stops protection; nothing is installed as a service or autostart entry. The first-run banner says the same instead of pointing at the README.
- **Clearer `run` description :** `help` calls `run` a foreground keep-alive, and the legacy `--daemon/-d` flags (which already ran in the foreground) no longer advertise background execution.
- **Launcher errors a beginner can act on :** if the binary is missing or not executable, each launcher prints a short Turkish message with the fix for that OS instead of a raw shell or Windows error.
- **Release packaging (Removed: `scripts/build.sh`) :** GoReleaser is the only release path. Every archive now carries its OS launcher (`.cmd`, `.command`, `.desktop` + `-launcher.sh`), README, LICENSE and CHANGELOG; `make dist` is the same as `make snapshot`. Pushing a `v*` tag runs tests and creates a draft GitHub release. Asset names are unchanged.
- **`logout` ends the internet session :** `logout` and `check --test-logout` now press the portal's End Session button (PrimeFaces request) instead of `GET /logout`, which only closed the web page session. Not yet tested on the live portal.
- **Captive-portal check :** a 204 from the test URL means connected; a 200 with an empty body or from a non-`generate_204` URL also counts as connected, anything else on 200 is `portal_login_needed` (#3, #4).
- **Credentials as `logx.Secret` :** `TCKimlik` and `Sifre` print `***` when formatted or logged; `.Reveal()` is used only for login, validation and masking (G-4).
- **One `.env` parser :** `internal/config/dotenv.go` (`ParseDotEnv`, `UpsertDotEnv`) replaces the second parser in `internal/cli` (M-5).
- **Smaller files :** `logx/analyze.go`, `portal/portal.go`, `logx/export.go`, `config/config.go` and `cli/usage.go` split by concern with no code changes; a test now fails on any non-test Go file over 250 lines (M-6..M-9, M-12).
- **Version :** builds without `-ldflags` (`go install ...@vX.Y.Z`) report the module version instead of `dev`; GoReleaser injects `v`-prefixed versions; a test keeps `plugin.yaml` in step with the newest CHANGELOG release (X-6).
- **Minimum Go 1.25 :** required by `golang.org/x/sys` v0.44.0.

### Fixed

- **Stale `run.lock` after a crash (#5) :** the single-run lock is now an OS file lock (`flock` / `LockFileEx`), so a leftover file with a reused PID no longer blocks `run`; the error message shows the lock path. Release keeps the file instead of deleting it, which closes an inode race where two processes could both hold the lock.
- **`settings set` kept backslashes (#1)** and **commands after legacy flags are rejected (#2)** (community PRs).

### Security

- **GO-2026-5024 (#6) :** `golang.org/x/sys` bumped from v0.30.0 to v0.44.0.

### CI

- Tests portable on Windows and macOS (isolated `APPDATA`/`LOCALAPPDATA`/`USERPROFILE`, path separators).
- `govulncheck` (stable Go) and `staticcheck` jobs for linux, windows and darwin.

## 2026-12-09 | v0.1.2 | Safer login, honest status, double-click setup

### Security

- **Hidden password input :** first-run and `settings set` no longer echo the password on screen.
- **No account lockout loop :** after `invalid_credentials` automatic login stops until the credentials change or the program restarts.
- **Correct login result :** a same-host redirect after login is no longer treated as success.

### Changed

- **Honest `status --json` :** stale state is reported as `disconnected` with `stale: true` instead of an old `login_failed`/`login_in_progress`.
- **Single instance and faster retry :** one running process per user; shorter check interval while offline.
- **Console :** only warnings and a human summary on screen; full log in the file (`--verbose` for everything).
- **Modular code :** daemon cycle, `check` and shared setup split into smaller files; one atomic file writer.
- **Docs :** README rewritten (English + Turkish), conventions files, decisions recorded in `docs/ASK.md`.

## Earlier unreleased (now part of v0.1.2)

### Changed

- **Daemon diagnostic logging:** added `cycle_id`, `cycle_seq`, `phase`, `duration_ms`, `check_duration_ms`, `login_duration_ms`, `verify_duration_ms`, `cycle_duration_ms`, `check_status`, `verify_status`, `check_error_code`, `check_reason`, `verify_error_code`, `verify_reason`, `reason`, `http_status`, `portal_host`, `location_host`, `current_ssid`, `target_ssid`, `on_target_network`, `backoff`, `failures`, `next_check_at`, `next_cycle`, `state`, `error_code`, `last_error`; run/once/check/logout lifecycle logs; safe `portal.ReasonOf`, `portal.HTTPStatusOf`, `safeReason`, `safeOSReason`; raw transport/server errors are not emitted.
- **`logs inspect`:** local + single-file + rotated analysis; human + JSON; `--file`, `--component`, `--phase`, `--error-code`, `--level`, `--recent`, `--max-bytes`; problem localization, top repeated issues, recommendations, error/reason explanations; obvious secret + T.C. Kimlik scrub; safe `Sanitize`.
- **`docs/LOGGING.md`:** complete log schema, phases, common problems, diagnosis workflow, safe sharing, source pointers.

## 2026-12-09 | v0.1.1 | Modular CLI, safer settings, launchers

### Changed

- Split `cmd/` implementation into a thin entrypoint + modular `internal/cli` commands, configuration, dotenv, logging, usage, interactive, pause, portal, and terminal helpers.
- Expanded `settings` / `config` UX: `set`, `show`, `init`, `path`, `--tc`, `--tc-kimlik`, `--kimlik`, `--password`, `--sifre`, `--password-stdin`, `--config`, `--force`, interactive first-run setup, actionable non-interactive hints, validation, masked output, preserved unrelated `.env` keys, `config.yaml` template, atomic `0600` writes, atomic replacement on Windows.
- Added validation for `--log-level` overrides (`debug`, `info`, `warn`, `error`, `warning`).
- Hardened `logx` attribute redaction for sensitive keys (passwords, TC/credentials, tokens, cookies, authorization, session IDs, private keys) while preserving existing T.C. Kimlik checksum masking and KVKK logs-export safeguards.
- Added no-args interactive launch + Windows console pause + `settings` shortcut + missing-credentials auto-setup.
- Added reproducible `scripts/build.sh` + `make dist` for `CGO_ENABLED=0` builds: linux/darwin amd64+arm64, windows amd64; per-target archives; `checksums.txt`.
- Added double-click launchers: Windows `.cmd`, macOS `.command`, Linux `.desktop` + shell; generated per-package launchers; cross-platform `.gitattributes`.
- Added MFMX repo conventions: `docs/TODO`, `docs/TODO.DONE`, `docs/NOTES`, `docs/STRUCTURE`, README metadata/session, `CHANGELOG`.

### Fixed

- Replace-existing atomic writes no longer remove the destination before rename on Windows.
- Windows `.env` permission documentation now grants current user read/write after disabling inheritance.
- `settings set` can preserve an already saved TC or password when only the other credential is supplied in non-interactive mode.

## 2026-12-08 | v0.1.0 | Go rewrite

- Public Go rewrite of GSBWIFI keep-alive with hardened HTTPS captive-portal login, keep-alive loop, structured KVKK-safe logging, `status --json`, `paths --json`, `check`, `logs`, `plugin.yaml`, cross-platform release targets.
