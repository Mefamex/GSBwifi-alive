# No OS service

> **Active Decision (2026-12-09):** The app never runs as an OS service or autostart entry; it works only while it is open.  
> **Scope / Impact:** README service sections, launchers, daemon design

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-09 - Should double click start the process directly, or run as a service?
- **Question:** Discussing double-click behavior, options included OS-level autostart (systemd user, launchd, Task Scheduler).
- **Options:** A: no change / B: UX tweaks / C: OS autostart / D: raw-binary double click via shortcuts
- **Decision:** No service, ever. Double click starts foreground `run`; launchers keep calling the binary without arguments, which asks for missing credentials and then runs (`docs/ASK.md` A-1, 2026-12-11).
- **Rationale:** The user wants the app to act only while it is open.
- **Raw Answer:** "servis olarak değil. hiçbir zaman bu uygulamayı servis olarak başlatmıyacağız. ne zaman uygulama açıksa o zaman işlev yapar" (source: OpenCode chat)
- **Decided By:** Developer
- **Status:** Active
