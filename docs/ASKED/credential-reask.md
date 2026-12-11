# Credential re-ask

> **Active Decision (2026-12-11):** When the portal rejects the T.C. Kimlik No or password, the double-click window asks for them again in place and continues; terminal `run` and NerveDispatch keep the old behavior.  
> **Scope / Impact:** `internal/cli/cmd_launch_reask.go`, `cmd_run.go`, `cmd_run_loop.go`, `cmd_launch.go`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-11 - What should happen on a wrong password?
- **Question:** The launcher only starts the program; the password is checked only when the portal asks for a login. On rejection the window printed a command (`gsbwifi-alive settings set`) that a non-technical user cannot run from that window. Ask again in place, also try a test login right after first setup, or leave it?
- **Options:** A: ask again in the same window / B: A + test login after first setup / C: leave it for now
- **Decision:** A. Only in the double-click window (terminal on both stdin and stdout). Not asked when the credentials come from environment variables (they override `.env`); after the user gives up it is not repeated every cycle.
- **Rationale:** End users must not need commands; no extra portal login at setup (B) keeps the number of logins down.
- **Raw Answer:** poll vote "Aynı pencerede yeniden sorsun"; earlier: "kafanda senaryolar kurarak son kullaniciya en iyi şekilde hitap edicek şekilde yap" (source: WhatsApp chat)
- **Decided By:** Developer
- **Status:** Active
