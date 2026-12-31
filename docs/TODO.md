# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. Live GSBWIFI checks (`logout`, `quota`, `once`, `run --replace`, multi-URL) and the long-run quota refresh are verified on Linux, as are the outage record and the daily summary (2026-12-28); Windows 11 passed on 2026-12-30; remaining work covers macOS, the Linux file-manager double-click, a real automatic update between releases and external integrations.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## Agent and Developer Rules

- **Sequential Execution:** Follow the Active Sprint top-to-bottom; do not branch off into out-of-scope side quests.
- **No Guessing:** Never code on unverified assumptions; route open decisions to `ASK.md` or constraints to `NOTES.md`.
- **Private Notes:** If `docs/NOTES.local.md` exists, read it by full path at session startup (search tools hide gitignored files). When working on a feature, also read `docs/features/<feature>.local.md` by full path if present. Never copy or summarize their contents into tracked files, commits, PRs, or CHANGELOG.
- **Red Lines:** Never run `sudo`, destructive `rm`, or unrequested refactors. `git push` to `main` was approved by Mefamex for this project's backlog (`docs/ASK.md` D-18); tags and releases only together with Mefamex. Use `make clean` for cleanup.
- **Archiving Rule:** Remove finished items from `TODO.md` and prepend them to [`docs/TODO.DONE.md`](./TODO.DONE.md) with timestamp and verification summary. Once `TODO.DONE.md` exceeds 15 items, move the oldest entries to `docs/archive/todo.done/YYYY-MM.md` (agents do not read `docs/archive/` on startup; use `grep` only when needed).
- **Continuous Checks:** Section 7 is a recurring list. Its rows are never moved to `TODO.DONE.md` or removed when done; run the rows that are due, update "Last done", and turn every problem found into a normal item.
- **Verification Rule:** No task is done without running a repeatable `build`, `test`, or `lint` command (exit code 0). In team/PR workflows, **CI is the authoritative proof**; record only the command + short result (not raw log dumps) in `TODO.DONE.md`.
- **Process Inbox First:** If "Developer Quick Inbox" is non-empty at session startup, triage every item before starting other work:
  1. Estimate Urgency and Importance if left blank; if uncertain, open a question in `ASK.md` and leave the item pending.
  2. Move the item to the right section:
     - High Urgency + High Importance → Active Sprint
     - High Urgency + Medium/Low Importance → Bottom of Active Sprint (quick win)
     - High Importance + Medium/Low Urgency → High Priority
     - Both Medium → Backlog
     - One Low, other at most Medium → Future Roadmap (or ask developer before Rejected)
     - Not a task → decision question to `ASK.md`, learned constraint/note to `NOTES.md` (or `docs/features/<feature>.md` if single-feature), private note to `docs/NOTES.local.md` (or `docs/features/<feature>.local.md`)
  3. Delete the triaged item from the Inbox. This section stays **empty** normally.

---

## 1. Developer Quick Inbox

*Empty.*

---

## 2. Active Sprint

*Empty.*

---

## 3. High Priority

Live tests need the real GSBWIFI network and the developer's own credentials, so an agent only prepares them and Mefamex runs them. Shared setup for every item below: the released v0.1.11 or newer, or a build of the current `main` (`make build`); `gsbwifi-alive paths --json` for `log_dir`, and `gsbwifi-alive logs inspect` for a readable summary of the log. A test passes only when every listed condition holds; record the result in `TODO.DONE.md` with the date and the build version.

- [ ] **wifiSentinel reads the portal helper during a login, live:** belongs to the `status --json` contract (`docs/ASK.md` D-13). The `gsbwifi-alive` side passed on 2026-12-28 (see `TODO.DONE.md`).
  - Steps: in wifiSentinel set `portal_helper_status_cmd="gsbwifi-alive status --json"` (or `WIFISENTINEL_PORTAL_HELPER_STATUS_CMD`) and watch one login cycle on GSBWIFI.
  - Pass: after a login in the log (`phase=login`) wifiSentinel reads `connected`. `portal_login_needed` is never written as a state and `login_in_progress` lasts under a second, so only `connected` is required.
- [ ] **OS verification (Windows, macOS, Linux desktop launchers):** belongs to `launchers/` and the unsigned-app guidance in both READMEs. Passed: Linux in a terminal (2026-12-28), Windows 11 by double-click on GSBWIFI (2026-12-30, `TODO.DONE.md`). Still open: macOS, and on Linux a double-click from the file manager.
  - Steps, once per OS, on a machine without a config: download the release archive for that OS, extract it (`gsbwifi-alive` is not on PATH: run commands from the extracted folder, for example `./gsbwifi-alive status --json`), double-click the launcher (`gsbwifi-alive.cmd`, `gsbwifi-alive.command`, `gsbwifi-alive.desktop` or `gsbwifi-alive-launcher.sh`). Follow the README text for SmartScreen or Gatekeeper and for `chmod +x` / desktop trust. Enter the credentials, let two checks run, close the window with Ctrl+C or its close button. Then run it again with the saved credentials.
  - Pass: the first start asks for the T.C. Kimlik No and the password twice, then prints one line per check; the window stays open while `run` works (`.desktop` and shell launchers pause for Enter at the end); the second start asks nothing; `./gsbwifi-alive status --json` from a normal terminal in the extracted folder shows `running: false` after the close; the README guidance matches what the OS showed (note any difference).
- [ ] **Automatic update on Windows and macOS, live:** belongs to [`features/update-check.md`](./features/update-check.md); Windows 11 passed on 2026-12-31 with a test build (`TODO.DONE.md`); macOS is open, and so is one real update from a published release.
  - Steps: `go test -count=1 -run RealProgram ./internal/update/` on each OS; then, when v0.1.16 is out, leave v0.1.15 (the first release with the automatic update) open by double-click until the newer one installs itself.
  - Pass: the window stays open and shows the new version; closing it ends every `gsbwifi-alive` process; one `.old-X.Y.Z` file, the previous version, stays beside the program.

---

## 4. Backlog (Medium & Low Priority)

- [ ] **English errors for invalid values:** an invalid `--log-level`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_UPDATE_CHECK` or `GSBWIFI_AUTO_UPDATE` prints an English error without a fix command ([`features/command-line.md`](./features/command-line.md) section 4).
- [ ] **`logs inspect` without a log file:** it prints an empty report and exits 0; the "no log file" branch in `internal/cli/cmd_logs_inspect.go` is never reached for `gsbwifi-alive.log`.
- [ ] **Raw error text in the update log:** `update not installed` writes the error into `detail` (`internal/cli/cmd_update_auto.go`), against the logging invariant.
- [ ] **`settings set <key> <value>` drops the comments of `config.yaml`.**
- [ ] **Flaky test on Windows CI:** `TestRunReplaceTakesOverRunningInstance` (`internal/cli/cmd_run_loop_test.go`) timed out once with "run instance did not start in time" (2026-12-31, PR 78) and passed on rerun.
- [ ] **Log the redirect path of an ineffective login:** on 2026-12-31 at 04:00 (Linux) the portal accepted the saved credentials with a same-host redirect, yet the captive portal stayed (`login_not_effective`); at 17:21 the same credentials logged in and `once` ended `connected`. The cause is unknown (quota `Total` shows as used up in both runs); with the redirect path (no query) in the log, the next case is diagnosable.

The live items below are all Linux, on the real GSBWIFI network with a current `main` build; see the shared setup under High Priority.

- [ ] **Resume after sleep (`phase=resume`):** belongs to v0.1.7 (`internal/daemon/events.go`, logged when a check runs at least 30 s late).
  - Steps: start `gsbwifi-alive run`, wait for one `phase=cycle_finished` check (the `cycle_started` line is DEBUG only), suspend the computer for at least 2 minutes (`systemctl suspend`), wake it and wait for the next check.
  - Pass: the log has one `phase=resume` line with `late_seconds` at or above 30 and roughly the sleep length, followed by a normal check; no outage is counted for the sleep (`offline_seconds` of the next `daily_summary` does not include it).
- [ ] **Quota login stops after rejected credentials, live (PR 46), only together with Mefamex:** belongs to `internal/daemon/quota_login.go`, `credentials.go`. This sends one wrong password to the portal; do not repeat it needlessly.
  - Steps: use v0.1.11 or newer (it contains PR 51), or a `main` build. Connect to GSBWIFI, log in, check the internet works, close any running `gsbwifi-alive`. Save a wrong password with `gsbwifi-alive settings set`. Start `gsbwifi-alive run --log-level debug` (the skip line is DEBUG; `-v` only mirrors the file level to the console) with the internet still up and leave it open for at least 65 minutes. Read the `phase=quota` lines; in a second terminal run `gsbwifi-alive status` and `gsbwifi-alive status --json`. Then, with `run` still open, save the correct password with `gsbwifi-alive settings set`.
  - Pass: exactly one rejected quota login in the 65 minutes (`quota refresh failed` with `invalid_credentials`, one stop notice, later `quota refresh skipped: login is suspended`); `state` stays `connected`, `last_error` is empty, `quota_error` is `invalid_credentials`; `status` shows below `kota hata` "Portal kayıtlı şifreyi kabul etmedi. İnternet şu an çalışıyor, ama koparsa yeniden bağlanılamayabilir. Şifrenizi değiştirdiyseniz: gsbwifi-alive settings set", and the `run` window shows the same text exactly once in the 65 minutes; after the password change the next check logs `credentials changed` and `quota refresh completed`, `quota_error` is empty and `status` no longer shows the text. If the lines show `web_session=none`, the page needs no login, no password was sent, and the rejection cannot be tested in that state: stop and record it.
- [ ] **Quota web-session reuse, live:** belongs to v0.1.9 (`internal/portal/quota_session.go`, `docs/features/quota-logout.md`).
  - Steps: leave `run` open for 3-4 hours on GSBWIFI, then count the values: `grep 'phase=quota' <log_dir>/gsbwifi-alive.log | grep -o 'web_session=[a-z]*' | sort | uniq -c`.
  - Pass: at least one `web_session=reused` (`relogin` alone also happens when reuse is broken), with no credential problem logged. On 2026-12-19 all 6 reads, and on 2026-12-27/28 all reads, were `none` (the portal showed the quota page without a login), so this stays open until a read that needed a login is seen; if every read stays `none`, record that the reuse path cannot be triggered live and rely on `internal/portal/quota_session_test.go`.

---

## 5. Future Roadmap

*Empty.*

---

## 6. Rejected / Out of Scope

- ~~**CAPTCHA automation:**~~ Never auto-solve CAPTCHA/OTP; report `captcha_required`.
- ~~**Wi-Fi control:**~~ No adapter toggles, network priority, SSID switching, or failover; `wifiSentinel` owns those.

---

## 7. Continuous Checks

Recurring work, never finished. Start with the rows that are due; "Last done" is the date of the last complete run.

| Check | When due | How to run | Pass | Last done |
| :--- | :--- | :--- | :--- | :--- |
| **All project `.md` files** | Before every release, and monthly | `git ls-files '*.md'`; compare every command, flag, JSON field, path, version and link with the code; then `go test -count=1 ./cmd/...`. A second agent, not the author, repeats the check. | No wrong claim left; both agents agree; tests ok | 2026-12-31 (author agent and a second agent) |
| **Feature documents in `docs/features/`** | In the same commit as any behavior change; full pass before every release | Compare `gsbwifi-alive help` and `internal/cli/usage_commands.go` with `docs/features/README.md`; run the "Verification command" of each file and update its "Last verified". | Every command and behavior is covered, nothing outdated | 2026-12-31 (second agent, all files; live-test notes not repeated) |
| **README EN/TR parity** | With every README change | `grep -c '^#' README.md README.tr.md`; `grep -c '^- ' README.md README.tr.md`; `wc -l README.md README.tr.md`; then read the changed paragraphs side by side; both `Updated` dates | Same sections and same facts | 2026-12-31 |
| **CI on `main`** | At session start and after every merge | `gh run list --branch main --limit 5` | Last run is green | 2026-12-31 |
| **Open PRs and issues** | At session start | `gh pr list`; `gh issue list` | Each one is answered, merged, or has an item here | 2026-12-31 |
| **Static analysis and vulnerabilities** | Weekly, and before every release (new vulnerabilities appear without a code change) | `make staticcheck`; `make vuln` | Exit code 0 for linux, windows and darwin | 2026-12-31 |
| **Dependency updates, applied by hand** | When Dependabot opens a PR, otherwise monthly | `go list -m -u all`; action versions in `.github/workflows/`; `STATICCHECK_VERSION`, `GOVULNCHECK_VERSION` in the `Makefile`; `goversioninfo` in `.goreleaser.yaml`. Dependabot only reports: raise the version by hand and close its PR (`docs/ASK.md` D-16). | Nothing outdated, or the reason is in `docs/NOTES.md` | 2026-12-31 |
| **Version consistency** | Before every release | `go test -count=1 -run PluginYAML ./internal/config/` (`plugin.yaml` = newest `CHANGELOG.md` heading); `grep -n -A4 Version cmd/gsbwifi-alive/versioninfo.json` (`TestVersionInfoMatchesChangelog` covers it); `gh release list --limit 1` shows the new version only after publishing, before that the previous one | Files agree; the release matches after publishing | 2026-12-31 (v0.1.15) |
| **Release checksums and attestation** | Before publishing each draft, and once after it | `gh release view vX.Y.Z --json assets --jq '.assets[].name'`; the commands in `docs/features/release-verification.md` section 5 | Six archives and `checksums.txt`; all verify | 2026-12-31 (v0.1.15, all assets) |
| **Leftover branches and worktrees** | After every merge | `git fetch --prune`; `git branch -a`; `git worktree list` | Only `main` and branches with an open PR or running work. Remove a branch only after its PR is merged or closed; never remove a locked worktree. | 2026-12-31: only `main`, no extra worktree |
| **No private content in tracked files** | Before every push (hook) and every release | `.githooks/pre-commit` enabled with `make install`; `gitleaks detect --redact --log-opts=--all`; `git ls-files '*.local*' '*.env' '*.log' '*state.json'`; path rules in `docs/NOTES.md` section 7, "Public history hygiene" | No leaks; only `docs/NOTES.local.example.md` is listed | 2026-12-31 |
| **Live tests on GSBWIFI** | After each change to login, logout or quota, together with Mefamex | Sections 3 and 4 of this file | Result recorded in `TODO.DONE.md` | 2026-12-31 (Linux `once` passed at 17:21; an earlier try was not effective, item in section 4); Windows login, quota, logout 2026-12-30 |
