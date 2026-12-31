# Quota and logout

> **What It Does:** Shows the portal's remaining quota (`quota`, `status`) and ends the internet session (`logout`) the same way the portal's End Session button does.  
> **Status:** Active (verified live on GSBWIFI Linux, including long runs)  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `aff5eff` (unit tests, code read); live 2026-12-19, commit `cb8524a` (`quota --json`, `logout`, `check --test-login --test-logout`, `status --json` persistence)  
> **Verification command:** `go test -count=1 -run 'Quota|EndSession' ./internal/portal/ ./internal/cli/ ./internal/daemon/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- `quota` must never end or change the internet session.
- Never print or log name, location, session/login time or recent activity from the portal page; only package type, MB, dates, remaining time.
- Do not use `GET /logout` to end the internet session; it only ends the web page session.
- Do not test `logout` on the live portal without Mefamex present (`docs/ASK.md` D-11).
- Never send credentials for a quota read while quota login is suspended, and never post empty credentials.
- Keep `status --json` changes additive; `schema_version` stays 1.

---

## 2. How It Works

- **Web session:** a separate `http.Client` with a cookie jar (`JSESSIONID`), no redirects followed, same-host checks.
- **quota:** GET `/index.html`; if it redirects to login, GET `/login.html`, POST credentials to `portal.login_url`, GET `/index.html` again; parse the "Kota Bilgileri" table into `plugin.QuotaReport` (`Sosyal Media`, `Toplam`; English labels on an English page). `Your quota is expired.` instead of a number counts as 0 MB and is shown as "kota bitti".
- **logout:** `EndSessionWithCredentials` first GETs `/index.html` without logging in (zero extra requests if the portal recognizes the session by IP/MAC); if `/index.html` redirects to login or renders a login form and credentials are available, it falls back to `webSessionLogin` (`JSESSIONID`), re-fetches `/index.html`, finds `servisUpdateForm`, its ViewState and the End Session button (`servisUpdateForm:j_idt127`), and POSTs a PrimeFaces partial request (`javax.faces.partial.execute=@all`, `Faces-Request: partial/ajax`); success only on an accepted `<partial-response>` without `<error>`/`<redirect>` or a same-origin redirect. On 401/403 it reads up to 64 KB for CAPTCHA markers (`CodeCaptchaRequired`); otherwise 403 maps to `CodeLoginFailed` and 401 to `CodeInvalidCredentials`. Existing `EndSession` and `EndSessionOutcome` signatures stay backwards-compatible.
- **Persistent quota:** while `run` is open the daemon refreshes it after a random 15-30 min gap (`plugin.QuotaRefreshMin`/`QuotaRefreshMax`; older than 30 min = stale); `status`/`check` read `quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`; last known values are kept on failure. Before each refresh `Portal.Reachable` is asked; off the GSBWIFI network the refresh is skipped without a login or an error.
- **Web session reuse:** `Portal.QuotaSession` keeps the cookie jar of the last accepted login in memory (never on disk, never logged) and tries it first. Only when `/index.html` redirects to login, or shows a login form without a readable quota table, does it log in once with a fresh jar, unless quota login is suspended. A transient redirect loop or login form after an accepted POST returns `CodeLoginFailed` (not `CodeInvalidCredentials`) so quota login is not falsely suspended. Quota label matching uses `fold()` so uppercase Turkish labels (`PAKET TİPİ`, `BAŞLANGIÇ TARİHİ`, `KALAN KOTA ZAMANI`) match. Any other failure (HTTP 5xx, timeout, page without a readable quota table) is reported as it is and the jar is kept. After 12 failed reads in a row (about 4.5 hours) the session is given up and the next read logs in, so a page that stays unreadable costs about 6 logins a day. While quota login is suspended it is never given up. `Quota` uses the same path. The `quota refresh completed` log line carries `web_session`: `reused` (no login sent), `relogin` (kept session expired or given up), `login` (first read), `none` (page readable without login).
- **Suspended quota login (`internal/daemon/quota_login.go`):** after one `invalid_credentials`, or 3 `captcha_required` in a row, on the quota path, and whenever automatic login is stopped, `run` reads the quota only with `Portal.QuotaWithoutLogin` (kept session, or a page readable without login) and sends no credentials. If the page asks for a login, the refresh is skipped and `quota_error` is `invalid_credentials` or `captcha_required`; the state stays `connected`. A quota rejection does not stop the captive-portal login. It resumes on the next check after the credentials change (a configuration that cannot be loaded, or has no credentials, does not count), after a verified portal login (which also clears these two values of `quota_error` at once), or after a restart. Solving the CAPTCHA in a browser alone does not resume it.
- **Rejection notice (`internal/cli/quota_rejection.go`):** below `kota hata`, `status` and `check` explain `invalid_credentials` and `captcha_required` in Turkish; `quota` does it on stderr after a failed read, not with `--json`. The rejection can be false, so the text never says the password is wrong. It says that the internet works only for a running program with a fresh `connected` status, or when `check` has just measured it. A rejected main login keeps its own message and `status` does not add this one; `check --test-login` with an accepted login hides it. `status` and `check` keep only the `kota hata` row when the saved status is stale or `.env` was saved after `last_check_at`: the credentials in use may never have been tried (`once` always prints the text). The `run` window prints it at the first rejection and then at most once per 24 h, also when single reads without a login succeed in between; a new rejection after new credentials or a verified login is shown at once (`Details.Rejection`, in memory only). The WARN stop notice in the log therefore only says that quota logins stopped and that a restart tries again, with `hint` for the command.
- **`quota` command:** one live read with a 30 s limit; on failure it prints the error code and reason and exits with 1. It does not write `state.json`. `quota --json` prints `packages`, each with `package_type`, `total_quota_mb`, `remaining_quota_mb`, `start_date`, `end_date`, `remaining_time` and, when known, `daily_usage_mb` and `estimated_empty_at`.
- **`logout` result:** exit code 0 when the request was accepted or there was no session, 1 on failure. It sets the saved status to `disconnected` only when no `run` is open; a running `run` logs in again when a later check finds the portal.
- **Forecast:** `run` stores each quota read in `history.json` (`internal/plugin/history.go`). Average use = quota spent over at most the last 3 days divided by wall-clock time, restarted at a renewal; at least 12 hours are required. `daily_usage_mb` / `estimated_empty_at` are additive. The warning (log, `run` window) appears at most once a day and only if the estimate is before `end_date`. Details: [`usage-history`](./usage-history.md).

---

## 3. Settings and Environment Variables

Uses the keep-alive credentials and `portal.login_url` host. `GSBWIFI_LOGOUT_URL` is kept for compatibility but the CLI `logout` no longer uses it.

---

## 4. Limits and Gotchas

- `logout` web-session fallback and `EndSessionWithCredentials` verified live on GSBWIFI Linux (`2026-12-13`).
- `quota --json` followed by `check --json` confirmed the extra web-session login does not disrupt the active internet session.
- Long run: 143 refresh gaps in the logs of 2026-12-13 to 12-18 have a median of 22 min (shortest 15); the only one over 31 min contains a 129 min break in all checks.
- With a used-up quota the portal still accepts logins and the probe still answers 204, so the state stays `connected`.
- The Turkish text of the used-up quota sentence has not been seen live; only a whole cell equal to a known used-up sentence (`usedUpSentences` in `quota_remaining.go`, optional "your", case/diacritics/end punctuation ignored) counts as 0 MB. Unlimited wording and any other text is an error with reason `quota_page_unrecognized`; add the real wording to the list when it is seen.
- Number parsing accepts `1,5`, `1.234,56`, `1,234.56`; `1.234` is ambiguous; NaN, Inf and negatives are rejected.

---

## 5. How to Test

Automated: verification command above. Live: `gsbwifi-alive quota --json` on GSBWIFI, then `grep phase=quota` in the log of a longer `run`.

---

## 6. Related Files

- `internal/portal/quota.go`, `quota_parse.go`, `web_session.go`, `html_scan.go` - quota.
- `internal/portal/end_session.go`, `end_session_html.go` - End Session.
- `internal/portal/quota_session.go` - kept web session, read without login.
- `internal/daemon/quota.go`, `quota_login.go`, `internal/plugin/quota.go`, `history.go` - refresh, suspension, contract, forecast.
- `internal/cli/cmd_quota.go`, `cmd_logout.go`, `cmd_check_quota.go`, `cmd_status.go`, `quota_forecast.go`, `quota_rejection.go` - CLI.

---

## 7. Links

- **Decisions:** `docs/ASKED/portal-quota.md`, `docs/ASKED/end-session-logout.md`
- **Open tasks:** the quota items in `docs/TODO.md` section 4 (rejected credentials, web-session reuse)
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
