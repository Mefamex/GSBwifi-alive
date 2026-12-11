# No OS service

> **Active Decision (2026-12-09):** The app never runs as an OS service or autostart entry; it works only while it is open.  
> **Scope / Impact:** README service sections, launchers, daemon design

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-11 - How should the docs and first-run text handle the "no service" rule?
- **Question:** Q-1b: the README still had a "Service" / "Servis olarak çalıştırma" section and the first-run banner told users to read it. Remove, keep, or rewrite?
- **Options:** A: remove both / B: remove only the startup hint / C: keep both / D: discuss.
- **Decision:** A, plus plain-language polish. Both READMEs now have a "While it runs / Çalışırken" section that says the program works only while the window is open, nothing is installed as a service or autostart entry, and nothing stays in the background. The first-run banner drops the service pointer and states the same rule in one line. `usage` describes `run` as foreground, and the legacy `--daemon/-d` help no longer claims background execution. Launchers print a readable Turkish message (with the fix for that OS) when the binary is missing or not executable.
- **Rationale:** Mefamex's rule is that the running process must be visible on screen. Lay users cannot judge that a `systemd`/launchd snippet is optional, so leaving it in the README works against the product; a missing-binary `command not found` wall was the only unhelpful first-run path left. Behaviour is unchanged; this is documentation and launcher text only.
- **Raw Answer:** "kafanda senaryolar kurarak son kullaniciya en iyi şekilde hitap edicek şekilde yap. cunki bazıları kod görmeyi veya gereksiz karmaşıkliğı çözemeyebilir" (source: WhatsApp)
- **Decided By:** Agent, under Mefamex's delegated authority
- **Status:** Active

### 2026-12-09 - Should double click start the process directly, or run as a service?
- **Question:** Discussing double-click behavior, options included OS-level autostart (systemd user, launchd, Task Scheduler).
- **Options:** A: no change / B: UX tweaks / C: OS autostart / D: raw-binary double click via shortcuts
- **Decision:** No service, ever. Double click starts foreground `run`; launchers keep calling the binary without arguments, which asks for missing credentials and then runs (`docs/ASK.md` A-1, 2026-12-11).
- **Rationale:** The user wants the app to act only while it is open.
- **Raw Answer:** "servis olarak değil. hiçbir zaman bu uygulamayı servis olarak başlatmıyacağız. ne zaman uygulama açıksa o zaman işlev yapar" (source: OpenCode chat)
- **Decided By:** Developer
- **Status:** Active
