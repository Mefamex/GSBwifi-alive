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

### 2026-12-31 17:41 +03:00 - Publish v0.1.15 without the maintainer signature
- **Done:** the unpublished first draft and tag were removed and v0.1.15 re-tagged at `4fcbb5c`; immutable releases turned on; published; the official Linux binary installed on the maintainer computer.
- **Verification:** draft tried in the Windows 11 VM (`version`, `self-test`, `update`, first-run window) plus a self-update with a test build of the same commit; checksum and attestation of the Linux archive; `update` reports current. Live `once` on GSBWIFI passed at 17:21 with the previous local build (`48a7ad4`).

### 2026-12-31 - Remove the maintainer signature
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

