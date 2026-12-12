# TODO - gsbwifi-alive

> **Context Anchor:**
> `gsbwifi-alive` provides a secure cross-platform GSBWIFI captive-portal keep-alive CLI. v0.1.3 (quota, End Session logout, credential re-ask) is published; the current milestone is the live GSBWIFI test with Mefamex. Remaining live checks require real GSBWIFI credentials/network or external NerveDispatch/wifiSentinel installations.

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

- [ ] **wifiSentinel parity & hardening (from 2026-12-13 cross-repo review):**
  - [ ] **`netinfo` OS detection:** Force `LC_ALL=C`/`LANG=C` on external commands, add Linux `iw dev <iface> link` + `nmcli -t` unescaping, dynamic macOS `networksetup -listallhardwareports` Wi-Fi interface detection, and `PATH`-injected fake-tool tests.
  - [ ] **`logx` & `daemon` privacy/safety:** Add `SafeSSID` wrapper (32-byte rune-safe + control/invalid UTF-8 escaping), harden `urlHost` (strip `<0x20`/`0x7f` pre-parse, filter `ReplacementChar`, 64-char cap), add path-username regex + `StripANSI` to `logs export`.
  - [ ] **JSON contracts (`plugin`):** Add `untrusted_fields` to `status --json` details, and additive `schema_version`, `app`, `version`, `os`, `arch`, `lock_file` fields to `paths --json`.
  - [ ] **Portal & update gating:** Add `portalMarkers` fallback scan on unknown `200 OK` probe responses; run background `notifyUpdates` in `run` only when connectivity is healthy (`StateConnected`).
  - [ ] **Launchers & `--replace`:** Pass `--replace` on interactive double-click launch (`cmdInteractiveLaunch` -> `cmdRunReask`) so reopening a launcher cleanly replaces an existing window.
  - [ ] **CI, GoReleaser & Hooks:** Add `windows/arm64` build, 3-OS `go test -race -count=1`, CI `-trimpath` `strings` leak check, `go vet` in `release.yml`, bundle `plugin.yaml` + `.env.example` in release archives, and add `/mnt/` + `gofmt` checks to `.githooks/pre-commit`.
  - [ ] **Long-horizon daemon test:** Add a simulated-clock multi-hour test verifying silent-probe rate limit (`A-3`) and quota refresh cadence.
- [ ] **Live test with Mefamex (together, not alone):** `check`/`doctor` baseline, `check --test-login`, `quota`, `quota --json`, `status`, `logout` (End Session with web-session fallback from #16), real internet + portal root check after logout, `check --test-login --test-logout`, verify post-login retry + fast `nmcli --rescan no` SSID timing, random 15-30 minute quota refresh while `run` is open (also check whether the web-session cookie can be reused instead of a new login each time), last-known quota restored after restart.
  - Also check whether the extra web-session login done by `quota` affects the running internet session.
- [ ] **Confirm multi-URL connectivity (`portal.test_urls` from #12) live:** test `generate_204` alongside `success.txt` / `connecttest.txt` while logged in and logged out to confirm a whitelisted 204 no longer masks a logged-out portal.

---

## 3. High Priority

- [ ] **External integration:** Run NerveDispatch plugin load/action and wifiSentinel `portal_helper_status_cmd="gsbwifi-alive status --json"` checks when installed.
- [ ] **OS verification:** Run double-click launchers on Windows, macOS, and Linux desktop; verify unsigned-app guidance.

---

## 4. Backlog (Medium & Low Priority)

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

Bitmiş maddeler `docs/TODO.DONE.md`'ye taşındı. Burada yalnız bu repo dışındaki açık madde kaldı.

### Düşük

- [ ] **W-5** (Bu repoda değil) wifiSentinel `ParseHelperStatus` alt dize yerine JSON `state` okuma; `docs/NOTES.md` not + `docs/TODO` backlog; ayrı wifiSentinel işi. **partial note/todo**
