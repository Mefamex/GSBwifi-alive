# Quota and logout

> **What It Does:** Shows the portal's remaining quota (`quota`, `status`) and ends the internet session (`logout`) the same way the portal's End Session button does.  
> **Status:** Active (verified live on GSBWIFI Linux; 15-30 min long-run cookie-reuse observation pending)  
> **Private notes:** No  
> **Last verified:** 2026-12-13, commit `627d734` (live `quota --json`, `logout`, `check --test-login --test-logout`, `status --json` persistence)  
> **Verification command:** `go test -count=1 -run 'Quota|EndSession' ./internal/portal/ ./internal/cli/ ./internal/daemon/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- `quota` must never end or change the internet session.
- Never print or log name, location, session/login time or recent activity from the portal page; only package type, MB, dates, remaining time.
- Do not use `GET /logout` to end the internet session; it only ends the web page session.
- Do not test `logout` on the live portal without Mefamex present (`docs/ASK.md` D-11).
- Keep `status --json` changes additive; `schema_version` stays 1.

---

## 2. How It Works

- **Web session:** a separate `http.Client` with a cookie jar (`JSESSIONID`), no redirects followed, same-host checks.
- **quota:** GET `/index.html`; if it redirects to login, GET `/login.html`, POST credentials to `portal.login_url`, GET `/index.html` again; parse the "Kota Bilgileri" table into `plugin.QuotaReport` (`Sosyal Media`, `Toplam`).
- **logout:** `EndSessionWithCredentials` first GETs `/index.html` without logging in (zero extra requests if the portal recognizes the session by IP/MAC); if `/index.html` redirects to login or renders a login form and credentials are available, it falls back to `webSessionLogin` (`JSESSIONID`), re-fetches `/index.html`, finds `servisUpdateForm`, its ViewState and the End Session button (`servisUpdateForm:j_idt127`), and POSTs a PrimeFaces partial request (`javax.faces.partial.execute=@all`, `Faces-Request: partial/ajax`); success only on an accepted `<partial-response>` without `<error>`/`<redirect>` or a same-origin redirect. Existing `EndSession` and `EndSessionOutcome` signatures stay backwards-compatible.
- **Persistent quota:** while `run` is open the daemon refreshes it after a random 15-30 min gap (`plugin.QuotaRefreshMin`/`QuotaRefreshMax`; each refresh is a fresh web login; older than 30 min = stale); `status`/`check` read `quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`; last known values are kept on failure. Before each refresh `Portal.Reachable` is asked; off the GSBWIFI network the refresh is skipped without a login or an error.

- **Forecast:** `run` stores each quota read in `history.json` (`internal/plugin/history.go`). Average use = quota spent over at most the last 3 days divided by wall-clock time, restarted at a renewal; at least 12 hours are required. `daily_usage_mb` / `estimated_empty_at` are additive. The warning (log, `run` window) appears at most once a day and only if the estimate is before `end_date`.

---

## 3. Settings and Environment Variables

Uses the keep-alive credentials and `portal.login_url` host. `GSBWIFI_LOGOUT_URL` is kept for compatibility but the CLI `logout` no longer uses it.

---

## 4. Limits and Gotchas

- `logout` web-session fallback and `EndSessionWithCredentials` verified live on GSBWIFI Linux (`2026-12-13`).
- `quota --json` followed by `check --json` confirmed the extra web-session login does not disrupt the active internet session.
- Number parsing accepts `1,5`, `1.234,56`, `1,234.56`; `1.234` is ambiguous; NaN, Inf and negatives are rejected.

---

## 5. How to Test

Automated: verification command above. Live (long-run): see "Long-run quota observation (`run` open 15-30 min)" in `docs/TODO.md`.

---

## 6. Related Files

- `internal/portal/quota.go`, `quota_parse.go`, `web_session.go`, `html_scan.go` - quota.
- `internal/portal/end_session.go`, `end_session_html.go` - End Session.
- `internal/daemon/quota.go`, `internal/plugin/quota.go` - refresh and contract.
- `internal/cli/cmd_quota.go`, `cmd_logout.go`, `cmd_check_quota.go`, `cmd_status.go` - CLI.

---

## 7. Links

- **Decisions:** `docs/ASKED/portal-quota.md`, `docs/ASKED/end-session-logout.md`
- **Open tasks:** "Long-run quota observation (`run` open 15-30 min)"
- **History:** `docs/TODO.DONE.md` (2026-12-09, 2026-12-11)
