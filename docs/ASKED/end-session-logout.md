# End Session logout

> **Active Decision (2026-12-09):** `logout` and `check --test-logout` end the internet session with the portal's End Session button (PrimeFaces request), not `GET /logout`; live testing only together with Mefamex.  
> **Scope / Impact:** `internal/portal/end_session*.go`, `internal/cli/cmd_logout.go`, `cmd_check_steps.go`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-09 - Should logout end the real internet session?
- **Question:** Live test showed `GET /logout` only ends the web page session ("Logout Successful") while internet stays; the portal's End Session button ends the internet session. Implement End Session?
- **Options:** A: separate End Session function, `/logout` kept / B: turn `logout` into End Session
- **Decision:** A for the code (`Portal.Logout` and `GSBWIFI_LOGOUT_URL` kept), and the CLI `logout` uses End Session. No live test without Mefamex.
- **Rationale:** `/logout` does not do what users expect; keeping the old API avoids breaking callers.
- **Raw Answer:** "logout onaylıyorum ama şimdi test etme. ben gelince beraber test ederiz." (source: OpenCode chat)
- **Decided By:** Developer
- **Status:** Active
