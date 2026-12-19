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

- [ ] **External integration:** Run NerveDispatch plugin load/action and wifiSentinel `portal_helper_status_cmd="gsbwifi-alive status --json"` checks when installed.
- [ ] **OS verification:** Run double-click launchers on Windows, macOS, and Linux desktop; verify unsigned-app guidance.

---

## 4. Backlog (Medium & Low Priority)

- [ ] **Observe on a real network (Linux):** a resume after sleep (`phase=resume`), the end of an outage (`phase=outage`) and a finished day (`phase=daily_summary`) in the log; all three are covered by tests only.
- [ ] **Quota web-session reuse, live:** the code now keeps the portal cookie between refreshes and logs in again only when it expired. Leave `run` open for a few hours on GSBWIFI and count `web_session=reused` vs `relogin` in `phase=quota` lines. On 2026-12-19 all 6 reads were `none`: the portal showed the quota page without a login, so the reuse path itself is still unseen live (`docs/features/quota-logout.md`).
- [ ] **Signed releases:** Add code signing/notarization when certificates are available.

---

## 5. Future Roadmap

*Empty.*

---

## 6. Rejected / Out of Scope

- ~~**CAPTCHA automation:**~~ Never auto-solve CAPTCHA/OTP; report `captcha_required`.
- ~~**Wi-Fi control:**~~ No adapter toggles, network priority, SSID switching, or failover; `wifiSentinel` owns those.
