# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. Live GSBWIFI checks (`logout`, `quota`, `once`, `run --replace`, multi-URL) and the long-run quota refresh are verified on Linux; remaining work covers Windows/macOS real-device verification and external integrations.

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

Live tests need the real GSBWIFI network and the developer's own credentials, so an agent only prepares them and Mefamex runs them. Shared setup for every item below: the released v0.1.11 or newer, or a build of the current `main` (`make build`); the daily summary item below needs a released build, `gsbwifi-alive paths --json` for `log_dir`, and `gsbwifi-alive logs inspect` for a readable summary of the log. A test passes only when every listed condition holds; record the result in `TODO.DONE.md` with the date and the build version.

- [ ] **External integration (NerveDispatch, wifiSentinel):** belongs to the `status --json` / `paths --json` contract and `plugin.yaml` (`docs/ASK.md` D-13).
  - Steps: install the NerveDispatch plugin from `plugin.yaml`, load it, and run `status_cmd` and `paths_cmd`, and two real actions from `plugin.yaml`: `quota` (read-only) and `export-logs`. In wifiSentinel set `portal_helper_status_cmd="gsbwifi-alive status --json"` (or `WIFISENTINEL_PORTAL_HELPER_STATUS_CMD`) and watch one login cycle.
  - Pass: the plugin loads without a schema error; `status --json` parses with `schema_version` 1 while `run` is open (`running: true`, `state` `connected`) and after `run` stops (`running: false`; `stale: true` and `state` `disconnected` once the last check is older than `max(3 * check_interval, 180s)`, `docs/ASK.md` V-8); `quota` returns the two packages and `export-logs` writes a support bundle; after a login in the log (`phase=login`) wifiSentinel reads `connected`. `portal_login_needed` is never written as a state and `login_in_progress` lasts under a second, so only `connected` is required.
- [ ] **OS verification (Windows, macOS, Linux desktop launchers):** belongs to `launchers/` and the unsigned-app guidance in both READMEs.
  - Steps, once per OS, on a machine without a config: download the release archive for that OS, extract it (`gsbwifi-alive` is not on PATH: run commands from the extracted folder, for example `./gsbwifi-alive status --json`), double-click the launcher (`gsbwifi-alive.cmd`, `gsbwifi-alive.command`, `gsbwifi-alive.desktop` or `gsbwifi-alive-launcher.sh`). Follow the README text for SmartScreen or Gatekeeper and for `chmod +x` / desktop trust. Enter the credentials, let two checks run, close the window with Ctrl+C or its close button. Then run it again with the saved credentials.
  - Pass: the first start asks for the T.C. Kimlik No and the password twice, then prints one line per check; the window stays open while `run` works (`.desktop` and shell launchers pause for Enter at the end); the second start asks nothing; `./gsbwifi-alive status --json` from a normal terminal in the extracted folder shows `running: false` after the close; the README guidance matches what the OS showed (note any difference).

---

## 4. Backlog (Medium & Low Priority)

All Linux, on the real GSBWIFI network with a current `main` build; see the shared setup under High Priority.

- [ ] **Resume after sleep (`phase=resume`):** belongs to v0.1.7 (`internal/daemon/events.go`, logged when a check runs at least 30 s late).
  - Steps: start `gsbwifi-alive run`, wait for one `phase=cycle_finished` check (the `cycle_started` line is DEBUG only), suspend the computer for at least 2 minutes (`systemctl suspend`), wake it and wait for the next check.
  - Pass: the log has one `phase=resume` line with `late_seconds` at or above 30 and roughly the sleep length, followed by a normal check; no outage is counted for the sleep (`offline_seconds` of the next `daily_summary` does not include it).
- [ ] **End of an outage (`phase=outage`, `connection restored`):** belongs to v0.1.8 (`internal/daemon/outage.go`).
  - Steps: with `run` open, `target_ssid` must be empty (with a target set, being off GSBWIFI is "not on the target network" and no outage is recorded, `recordCycle` in `internal/daemon/history.go`) and no other network (Ethernet, a saved Wi-Fi) may take over. Turn the Wi-Fi radio off for 2-3 checks, turn it on again and wait for the next healthy check. Do not use `logout` for this, it is a different case.
  - Pass: one INFO line `connection restored` with `phase=outage`, `started_at`, `offline_seconds` close to the real gap (it starts at the first failed check, so allow about one `check_interval` of difference), `failed_checks` at or above 1 and `first_error_code`; `gsbwifi-alive logs inspect --json` lists the same outage in `outages`; `status` shows the outage under `bugün`.
- [ ] **Daily summary (`phase=daily_summary`), released build:** belongs to v0.1.7 (`internal/daemon/history.go`, `history.json`).
  - Seen so far: once, in a live log on 2026-12-19, written by a development build after v0.1.6, for day 2026-12-17. Not yet seen from a released build (v0.1.7 or newer), and the values were not compared with the `status` rows.
  - Steps: use a released build (v0.1.11 or newer), not a `main` build, and keep `run` open across midnight, or start it again on the next day; the line appears at the first quota read or check of the next recorded day. Next day, read the `dün` row of `gsbwifi-alive status`.
  - Pass: exactly one `phase=daily_summary` line for the finished day with `day`, `checks`, `outages`, `offline_seconds`, `logins`, `quota_used_mb`; `outages`, `offline_seconds`, `logins` equal the `dün` row and `quota_used_mb` differs by at most 1 MB (the log truncates, `status` rounds); `checks` is not shown by `status`, so it is not compared; no second line for the same day after a restart.
- [ ] **Unrecognized or used-up quota page, live (PR 44):** belongs to `internal/portal/quota_remaining.go`, `reason.go`.
  - Steps: connect to GSBWIFI and run `gsbwifi-alive quota` with the real credentials (read-only). Then leave `run` open for one refresh and read the `phase=quota` lines.
  - Pass: both packages print with numbers (a used-up package shows 0 MB, needs a used-up account; otherwise the unit tests cover it). If the portal shows wording the program does not know, `quota` fails and `run` logs `reason=quota_page_unrecognized` while the internet stays `connected`; `gsbwifi-alive logs inspect` prints the "kota sayfası tanınmadı" advice. Note the exact wording (no personal data) and add it to `usedUpSentences` in `quota_remaining.go`.
- [ ] **Quota login stops after rejected credentials, live (PR 46), only together with Mefamex:** belongs to `internal/daemon/quota_login.go`, `credentials.go`. This sends one wrong password to the portal; do not repeat it needlessly.
  - Steps: use v0.1.11 or newer (it contains PR 51), or a `main` build. Connect to GSBWIFI, log in, check the internet works, close any running `gsbwifi-alive`. Save a wrong password with `gsbwifi-alive settings set`. Start `gsbwifi-alive run --log-level debug` (the skip line is DEBUG; `-v` only mirrors the file level to the console) with the internet still up and leave it open for at least 65 minutes. Read the `phase=quota` lines; in a second terminal run `gsbwifi-alive status` and `gsbwifi-alive status --json`. Then, with `run` still open, save the correct password with `gsbwifi-alive settings set`.
  - Pass: exactly one rejected quota login in the 65 minutes (`quota refresh failed` with `invalid_credentials`, one stop notice, later `quota refresh skipped: login is suspended`); `state` stays `connected`, `last_error` is empty, `quota_error` is `invalid_credentials`; `status` shows below `kota hata` "Portal kayıtlı şifreyi kabul etmedi. İnternet şu an çalışıyor, ama koparsa yeniden bağlanılamayabilir. Şifrenizi değiştirdiyseniz: gsbwifi-alive settings set", and the `run` window shows the same text exactly once in the 65 minutes; after the password change the next check logs `credentials changed` and `quota refresh completed`, `quota_error` is empty and `status` no longer shows the text. If the lines show `web_session=none`, the page needs no login, no password was sent, and the rejection cannot be tested in that state: stop and record it.
- [ ] **Quota web-session reuse, live:** belongs to v0.1.9 (`internal/portal/quota_session.go`, `docs/features/quota-logout.md`).
  - Steps: leave `run` open for 3-4 hours on GSBWIFI, then count the values: `grep 'phase=quota' <log_dir>/gsbwifi-alive.log | grep -o 'web_session=[a-z]*' | sort | uniq -c`.
  - Pass: at least one `web_session=reused` (`relogin` alone also happens when reuse is broken), with no credential problem logged. On 2026-12-19 all 6 reads were `none` (the portal showed the quota page without a login), so this stays open until a read that needed a login is seen; if every read stays `none`, record that the reuse path cannot be triggered live and rely on `internal/portal/quota_session_test.go`.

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
| **All project `.md` files** | Before every release, and monthly | `git ls-files '*.md'`; compare every command, flag, JSON field, path, version and link with the code; then `go test -count=1 ./cmd/...`. A second agent, not the author, repeats the check. | No wrong claim left; both agents agree; tests ok | 2026-12-27 (author agent and a second agent) |
| **Feature documents in `docs/features/`** | In the same commit as any behavior change; full pass before every release | Compare `gsbwifi-alive help` and `internal/cli/usage_commands.go` with `docs/features/README.md`; run the "Verification command" of each file and update its "Last verified". | Every command and behavior is covered, nothing outdated | 2026-12-27 |
| **README EN/TR parity** | With every README change | `grep -c '^#' README.md README.tr.md`; `grep -c '^- ' README.md README.tr.md`; `wc -l README.md README.tr.md`; then read the changed paragraphs side by side; both `Updated` dates | Same sections and same facts | 2026-12-27 |
| **CI on `main`** | At session start and after every merge | `gh run list --branch main --limit 5` | Last run is green | 2026-12-27 |
| **Open PRs and issues** | At session start | `gh pr list`; `gh issue list` | Each one is answered, merged, or has an item here | 2026-12-27 |
| **Static analysis and vulnerabilities** | Weekly, and before every release (new vulnerabilities appear without a code change) | `make staticcheck`; `make vuln` | Exit code 0 for linux, windows and darwin | 2026-12-27 |
| **Dependency updates, applied by hand** | When Dependabot opens a PR, otherwise monthly | `go list -m -u all`; action versions in `.github/workflows/`; `STATICCHECK_VERSION`, `GOVULNCHECK_VERSION` in the `Makefile`; `goversioninfo` in `.goreleaser.yaml`. Dependabot only reports: raise the version by hand and close its PR (`docs/ASK.md` D-16). | Nothing outdated, or the reason is in `docs/NOTES.md` | 2026-12-27 |
| **Version consistency** | Before every release | `go test -count=1 -run PluginYAML ./internal/config/` (`plugin.yaml` = newest `CHANGELOG.md` heading); `grep -n -A4 Version cmd/gsbwifi-alive/versioninfo.json` (`TestVersionInfoMatchesChangelog` covers it); `gh release list --limit 1` shows the new version only after publishing, before that the previous one | Files agree; the release matches after publishing | 2026-12-27 |
| **Release signature and attestation** | Before publishing each draft, and once after it | `gh release view vX.Y.Z --json assets --jq '.assets[].name'`; the commands in `docs/features/release-verification.md` section 5 | Six archives, `checksums.txt`, and from v0.1.12 `checksums.txt.sig`; all verify | 2026-12-27 (v0.1.11, attestation of `checksums.txt`; the signature starts with v0.1.12) |
| **Leftover branches and worktrees** | After every merge | `git fetch --prune`; `git branch -a`; `git worktree list` | Only `main` and branches with an open PR or running work. Remove a branch only after its PR is merged or closed; never remove a locked worktree. | 2026-12-27: cleaned after the merges of that day |
| **No private content in tracked files** | Before every push (hook) and every release | `.githooks/pre-commit` enabled with `make install`; `gitleaks detect --redact --log-opts=--all`; `git ls-files '*.local*' '*.env' '*.log' '*state.json'`; path rules in `docs/NOTES.md` section 7, "Public history hygiene" | No leaks; only `docs/NOTES.local.example.md` is listed | 2026-12-27 |
| **Live tests on GSBWIFI** | After each change to login, logout or quota, together with Mefamex | Sections 3 and 4 of this file | Result recorded in `TODO.DONE.md` | See sections 3 and 4 |
