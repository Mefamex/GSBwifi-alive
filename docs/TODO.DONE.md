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

### 2026-12-31 19:20 +03:00 - Security hardening
- **Done:** pinned GitHub update hosts/HTTPS, build-gated `GSBWIFI_UPDATE_URL`, pending backup/checksum/candidate caps, same-origin portal redirects and HTML control-char scrub; added `fsutil.ReadFileBounded` + `OpenNoFollow` + dir `fsync` + hardened `icacls`; bounded config/state/log reads, `MaxCheckInterval` (86400s) and backoff overflow guard; hardened lock/PID/history/stale-status/supervisor/stop/open/`StripANSI`/XDG paths; hardened launchers, CI/release workflows (`persist-credentials: false`, `concurrency`), and `.goreleaser.yaml`.
- **Verification:** `make verify`, `make staticcheck`, `desktop-file-validate launchers/gsbwifi-alive.desktop`, `GOOS=windows go vet ./...` exit 0.

### 2026-12-31 18:41 +03:00 - Audit hardening
- **Done:** fixed interactive setup `--config` drop, `stop`/`--replace` vs update handoff race, escaped Windows user path redaction, rollback log raw error leak, `slog.KindAny` TC masking, `cyclelog` SSID sanitization/escaping via `logx.SafeSSID`, EndSession 403/CAPTCHA, quota web-login false `invalid_credentials`, uppercase Turkish quota labels, `LockFree` TOCTOU, Windows `ProcessAlive` access-denied/exit-code handling, atomic zip/swap rename, rotate reopen on failure, Winsock error mapping, CAPTCHA backoff after connected, backward clock jumps, Turkish config errors/fix commands, quoted dotenv inline comments, log file filter, `paths --config` help, `writeJSON` in `update`, and `WriteMeta` warning.
- **Verification:** `make verify`, `make staticcheck`, `GOOS=windows go vet` exit 0.

### 2026-12-31 18:27 +03:00 - Backlog sprint (6 items)
- **Done:** `AnalyzeFile` returns `os.ErrNotExist` when no log files exist; `logUpdateError` logs safe classified `reason` via `update.SafeReason`; `SetConfigKey` preserves YAML comments and key order via `yaml.Node`; invalid `--log-level`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_UPDATE_CHECK` and `GSBWIFI_AUTO_UPDATE` return Turkish errors with fix commands; `login_not_effective` logs path-only `redirect_path` and `location_path`; `TestRunReplaceTakesOverRunningInstance` fails fast on early exit and extends its startup deadline to 20s.
- **Verification:** `make verify`, `make staticcheck`, `go test -count=5 -race -run TestRunReplaceTakesOverRunningInstance ./internal/cli/` exit 0.

### 2026-12-31 17:52 +03:00 - Audit of the documents after v0.1.15
- **Done:** two agents checked the tracked `.md` files; fixed stale text in ASK, ASKED, TODO, READMEs, STRUCTURE and feature documents, and ran the due continuous checks.
- **Verification:** `make verify` exit 0; `sha256sum -c` and `gh attestation verify` for all v0.1.15 assets; no broken relative link.

### 2026-12-31 17:41 +03:00 - Publish v0.1.15 without the maintainer signature
- **Done:** the unpublished first draft and tag were removed and v0.1.15 re-tagged at `4fcbb5c`; immutable releases turned on; published; the official Linux binary installed on the maintainer computer.
- **Verification:** draft tried in the Windows 11 VM (`version`, `self-test`, `update`, first-run window) plus a self-update with a test build of the same commit; checksum and attestation of the Linux archive; `update` reports current. Live `once` on GSBWIFI passed at 17:21 with the previous local build (`48a7ad4`).

### 2026-12-31 17:04 +03:00 - Remove the maintainer signature
- **Done:** updates check SHA-256, the candidate's `version` and `self-test` only; signing script, public key and signature code deleted (`docs/ASKED/auto-update.md`). v0.1.15 is to be tagged again without it.
- **Verification:** `make verify`, `make staticcheck`, `go vet ./...` for windows, darwin and linux exit 0.

### 2026-12-31 07:52 +03:00 - Prepare v0.1.15
- **Done:** `CHANGELOG.md` heading, `plugin.yaml` and `versioninfo.json` set to 0.1.15; the tag produces a draft that Mefamex signs and publishes.
- **Verification:** `make verify`, `make staticcheck`, `make vuln` exit 0.

### 2026-12-31 04:03 +03:00 - Update, Windows and GSBWIFI checks of the night
- **Done:** automatic update tried in the Windows 11 VM with a throwaway key (double-click window: v0.9.1 to v0.9.2 in the same window, previous binary kept, closing the window ended both processes); Ctrl+C and lone Esc in the password prompt; live `check`, `once`, `quota`, `logout`, `run`, `stop` on GSBWIFI from Linux with `48a7ad4`.
- **Found:** the live login was accepted by the portal but not effective (open item in `TODO.md`); `run`, `status` and `stop` behaved as expected.

### 2026-12-31 03:01 +03:00 - Automatic update with signature check
- **Changes:** design of wifiSentinel ported: 72 h wait, candidate `self-test`, supervisor in the same terminal, way back, `auto_update`; every install verifies `checksums.txt.sig`. Signature check awaits approval (`docs/ASK.md` Q-1).
- **Verification:** `make verify`, `make staticcheck`, `go vet` for windows, darwin, linux; real builds updated over loopback (`TestRealProgramUpdatesItself`) and in a scripted Linux terminal (Ctrl+C, SIGTERM, SIGINT, SIGHUP: exit 0, no process left). Windows and macOS not run.

### 2026-12-30 22:25 +03:00 - Windows live test and first-run polish
- **Changes:** on Windows 11 (VMware, USB Wi-Fi, GSBWIFI) v0.1.14 passed first-run setup, offline SmartScreen, login, quota, second-`run` refusal, logout and automatic re-login, close and reopen, log export with no T.C. number; a local mock portal covered wrong password and `stop`. Fixed: `*` on password entry, the "next step" line in the first run, the doubled quota warning, `logs inspect` noise, pid in `status`; READMEs describe the offline SmartScreen window.
- **Verification:** `make verify` exit 0; `go vet` for windows, darwin, linux; `*` entry tried on Linux and Windows terminals.

### 2026-12-28 07:36 +03:00 - Publish v0.1.14
- **Changes:** Mefamex signed `checksums.txt`; the draft was published with the signature.
- **Verification:** signature verified against `release-signers`, `sha256sum -c` on all 6 archives, `update --apply` reports v0.1.14 current.

### 2026-12-28 05:12 +03:00 - Manifest `settings_cmd`
- **Changes:** asked by the NerveDispatch session; `plugin.yaml` runs `gsbwifi-alive settings`, which masks the credentials. Goes into the next release.
- **Verification:** `make verify` exit 0.

### 2026-12-28 05:05 +03:00 - Prepare v0.1.14
- **Changes:** version bumped in `plugin.yaml`, `versioninfo.json` and CHANGELOG; the draft release waits for Mefamex to sign and publish it.
- **Verification:** `make verify` exit 0; gitleaks in the pre-push hook.

### 2026-12-28 04:58 +03:00 - Compact console warnings
- **Changes:** screen output is time, level and message with one value per line; file-only fields and the repeated cycle summary are left out; the log file is unchanged (`docs/ASKED/console-output.md`).
- **Verification:** `make verify` exit 0.

### 2026-12-28 01:26 +03:00 - Linux launcher of v0.1.13 in a terminal
- **Changes:** released linux_amd64 archive, empty temporary HOME, portal and test URLs on a closed local port: `gsbwifi-alive-launcher.sh` asked for the credentials on the first start without echoing the password, kept `run` open, ended with Ctrl+C and Enter (exit 0, `running: false`), and asked nothing on the second start. Raw `WARN` log lines appear beside the progress lines (`ASK.md` Q-1).
- **Verification:** scripted pseudo-terminal run, both starts; no desktop double-click, Windows or macOS.

