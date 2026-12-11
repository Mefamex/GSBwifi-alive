# Credential re-ask

> **Active Decision (2026-12-11):** In the double-click window, right after first setup the credentials are tried once on the portal, and whenever the portal rejects them they are asked again in place; terminal `run` and NerveDispatch keep the old behavior.  
> **Scope / Impact:** `internal/cli/cmd_launch_reask.go`, `cmd_launch_setup_check.go`, `cmd_run.go`, `cmd_run_loop.go`, `cmd_launch.go`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-11 - Also try the credentials right after first setup?
- **Question:** The proposal list had two items: ask again in place (already done) and a trial login right after first setup, so a wrong password is caught even when the user is already online and the portal does not ask.
- **Options:** accept both / only the first
- **Decision:** Both. After first setup one portal web login (the one the quota reader uses) checks the saved credentials; a rejection asks again (at most three times). If the portal cannot be reached (not on GSBWIFI, timeout, CAPTCHA) the program says so and continues.
- **Rationale:** Catches a wrong password while the user is still at the window; one extra web login only on first setup.
- **Raw Answer:** "5) önerilerini kabul ediyorum" (source: WhatsApp chat)
- **Decided By:** Developer
- **Status:** Active

### 2026-12-11 - What should happen on a wrong password?
- **Question:** The launcher only starts the program; the password is checked only when the portal asks for a login. On rejection the window printed a command (`gsbwifi-alive settings set`) that a non-technical user cannot run from that window. Ask again in place, also try a test login right after first setup, or leave it?
- **Options:** A: ask again in the same window / B: A + test login after first setup / C: leave it for now
- **Decision:** A. Only in the double-click window (terminal on both stdin and stdout). Not asked when the credentials come from environment variables (they override `.env`); after the user gives up it is not repeated every cycle.
- **Rationale:** End users must not need commands; no extra portal login at setup (B) keeps the number of logins down.
- **Raw Answer:** poll vote "Aynı pencerede yeniden sorsun"; earlier: "kafanda senaryolar kurarak son kullaniciya en iyi şekilde hitap edicek şekilde yap" (source: WhatsApp chat)
- **Decided By:** Developer
- **Status:** Active
