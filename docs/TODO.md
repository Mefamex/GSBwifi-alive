# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. v0.1.3 (quota, End Session logout, credential re-ask) is prepared; the current milestone is publishing it and the live GSBWIFI test with Mefamex. Remaining live checks require real GSBWIFI credentials/network or external NerveDispatch/wifiSentinel installations.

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

- [ ] **Live test with Mefamex (together, not alone):** `check` baseline, `check --test-login`, `quota`, `quota --json`, `status`, `logout` (End Session), real internet + portal root check after logout, `check --test-login --test-logout`, random 15-30 minute quota refresh while `run` is open (also check whether the web-session cookie can be reused instead of a new login each time), last-known quota restored after restart.
  - **Risk to check first:** `EndSession` opens `/index.html` with a fresh cookie jar and does not log in. If the portal ties the active session to the browser's `JSESSIONID` (not to the IP/MAC), `logout` will report "no session" and do nothing; then it must log in first (as `quota` does) before pressing End Session.
  - Also check whether the extra web-session login done by `quota` affects the running internet session.
- [ ] **Connectivity check uses more than one page (Mefamex 2026-12-11: "sadece google'a bakıp internet gelmiyorsa yok demek yanlis olabilir"):** in the live test compare `generate_204` with other pages (another plain-HTTP check URL, the portal root / session page) while logged in and logged out; then decide which combination says connected/logged out.
- [ ] **Confirm the `generate_204` finding live:** on 2026-12-09 the portal answered 204 on `connectivitycheck.gstatic.com/generate_204` while the internet session was ended. If confirmed, `CheckInternet` (204 = connected) can report `connected` while logged out; pick a test URL or a portal-root check that the portal does not whitelist.
- [ ] **Release v0.1.3:** `CHANGELOG.md` heading and `plugin.yaml` version done (`293094e`, CI green); left: `git tag -a v0.1.3` + push (creates the draft release), then publish the draft. Mefamex (2026-12-11): publish before the live test, users can report problems ("hatta release bile yayınlayabiliriz").

---

## 3. High Priority

- [ ] **External integration:** Run NerveDispatch plugin load/action and wifiSentinel `portal_helper_status_cmd="gsbwifi-alive status --json"` checks when installed.
- [ ] **OS verification:** Run double-click launchers on Windows, macOS, and Linux desktop; verify unsigned-app guidance.
- [ ] **Machine leftovers (deferred, "sonra tekrar bakarız"):** the older Python implementation (`python-GSBwifi-alive`, own `.venv`, `.env`, `config.ini`) is still on disk; it does not honor `run.lock`, so never run it together with this app. Decide later whether to remove it.

---

## 4. Backlog (Medium & Low Priority)

- [ ] **Windows ACL:** Optionally apply `icacls` `/inheritance:r /grant:r "%USERNAME%:R,W"` automatically for `.env` when requested.
- [ ] **Signed releases:** Add code signing/notarization when certificates are available.

---

## 5. Future Roadmap

*Empty.*

---

## 6. Rejected / Out of Scope

- ~~**CAPTCHA automation:**~~ Never auto-solve CAPTCHA/OTP; report `captcha_required`.
- ~~**Wi-Fi control:**~~ No adapter toggles, network priority, SSID switching, or failover; `wifiSentinel` owns those.

---

## 7. Remaining Orta / Düşük maddeler - geri bildirim raporu (2026-12-09)

Bitmiş maddeler 2026-12-11 `docs/TODO.DONE.md`'ye taşındı (madde - commit eşlemesi oradaki "Feedback report items closed" kaydında). Burada yalnız açık kalanlar var.

### Orta

- [ ] **N-1** `config` / `settings` iki komut; bayrak takma adlarının küçültülmesi; V-4 kalan alias temizliği. **partial** Bekliyor: V-4 gizli takma adları bir sürüm tutuyor; bir sonraki yayından sonra kaldırılacak.

### Düşük

- [ ] **W-5** (Bu repoda değil) wifiSentinel `ParseHelperStatus` alt dize yerine JSON `state` okuma; `docs/NOTES.md` not + `docs/TODO` backlog; ayrı wifiSentinel işi. **partial note/todo**
