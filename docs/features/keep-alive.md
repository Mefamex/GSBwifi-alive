# Keep-alive

> **What It Does:** Keeps a GSBWIFI captive-portal session alive: checks connectivity in a loop and logs in again when the portal asks for it.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `aff5eff` (unit tests, code read); live on Linux GSBWIFI 2026-12-19, commit `cb8524a` (`logout`, `once`, `run --replace`, multi-URL)  
> **Verification command:** `go test -count=1 ./internal/daemon/ ./internal/portal/` -> `ok` for both

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never send credentials to any host other than `portal.login_url`'s host, never over plain HTTP, never follow redirects on login.
- Never keep retrying after `invalid_credentials`; automatic login stays off until the credentials change or the program restarts (account lockout risk). In a double-click window the user is asked for new credentials in place; never re-ask when `GSBWIFI_TC_KIMLIK`/`GSBWIFI_SIFRE` come from the environment (they override `.env`).
- Never log in on a timed-out probe unless the portal host itself answered over verified HTTPS in the same cycle.
- Never solve or forward CAPTCHA/OTP; report `captcha_required` and back off.
- Never run as an OS service or autostart entry; it works only while the app is open (`docs/ASK.md` D-14).
- Never let two instances run; `run` holds `run.lock` with an OS file lock ([`single-instance`](./single-instance.md)).

---

## 2. How It Works

1. `run` (or double click, which passes `--replace`) loads config, acquires `run.lock` (gracefully replacing a verified running instance when `--replace` is set), starts `daemon.Run`.
2. Each cycle: optional SSID filter (Linux uses `nmcli dev wifi list --rescan no` so it avoids triggering a 3-4 s active scan, then `iw dev <if> link` and `iwgetid -r`; Windows `netsh`, macOS `networksetup`), `Portal.CheckInternet` on `portal.test_urls` (or `portal.test_url`).
3. 204 (or the expected body for `success.txt` / `connecttest.txt`, an empty 200 from a `generate_204` address, or for any other address a 200 without portal text) means connected; any portal redirect or intercepted probe takes precedence over a whitelisted 204 and triggers `Portal.Login` to `portal.login_url`, which closes idle connections after success (GSBWIFI no longer answers the ones opened before it), followed by bounded post-login verification retries (default 3 attempts, 4 s per-attempt timeout, 1 s delay).
   - **Silent probe:** if every probe times out (10 s, no redirect), `Portal.Reachable` sends one credential-free `GET https://<portal host>/` (20 s limit). An answer below 500 without a cross-host redirect means "logged out" and takes the same login path; otherwise the cycle stays `disconnected` / `timeout`. Other probe errors (DNS, refused, cross-host redirect) never take this path. One login per cycle; after 3 consecutive silent-probe logins that do not bring the internet back (`silentLoginLimit`), at most one per 15 minutes (`silentLoginPause`) while connectivity is still polled.
4. Result goes to `state.json` (`status --json` contract, including `details.untrusted_fields`) and the log (`SafeSSID` + sanitized `location_host`; on `reason=login_not_effective`, path-only `redirect_path` and `location_path` without query, fragment, matrix params, host or credentials).
   - **Login by another process:** `once` and `check --test-login` never write the `state.json` of a running `run`, also when that `run` started after `once` did (`ownedByAnotherRun` in `internal/daemon/state.go`). They announce the login in their own `login-<pid>.json` in the state folder (PID and start time only) and remove it afterwards; `status` reports `login_in_progress` while such a file belongs to a live process and is under 5 minutes old. The next login removes leftovers.
5. Double-click window only (`cmdRunReask`): after a cycle that ends in `invalid_credentials`, ask for TC and password again, save to `.env`; the daemon re-reads `.env` while login is suspended and retries on the next cycle. If the user gives up, it is not asked again until another outcome.
6. Next delay: `check_interval` when connected; 10 s while disconnected; on `login_failed` and `captcha_required` it doubles from 2x to at most 16x `check_interval`, capped at 5 min and 15 min; `check_interval` while credentials are rejected (only connectivity is checked). While connected, a due quota refresh can bring the next check forward.
   - **Repeated CAPTCHA:** after 3 `captcha_required` in a row (`captchaStopAfter`) automatic login stops like after a rejection; while the state stays `captcha_required` connectivity is checked every 15 min (normal `check_interval` while `connected`). It resumes when the credentials change or the program restarts.
7. Stopping (Ctrl+C, closed window, `SIGTERM`) during a check drops that check: `state.json` keeps the last real result with `running: false`.

---

## 3. Settings and Environment Variables

`check_interval` / `GSBWIFI_CHECK_INTERVAL` (default 60 s, minimum 5 s), `target_ssid` / `GSBWIFI_TARGET_SSID`, `portal.*` / `GSBWIFI_LOGIN_URL`, `GSBWIFI_TEST_URL`, `GSBWIFI_TEST_URLS` (comma-separated; when set, `test_url` is not used), `GSBWIFI_USERNAME_FIELD`, `GSBWIFI_PASSWORD_FIELD`, `GSBWIFI_SUCCESS_TEXT`. Defaults: `config.example.yaml`.

---

## 4. Limits and Gotchas

- With `target_ssid` set, a failed or empty SSID lookup counts as "not on the target network": the state is `disconnected`, no login is tried and no outage is recorded. Windows 11 24H2+ and macOS 14+ hide the SSID without location permission.
- With several test URLs one portal answer outweighs any 204, and one healthy URL is enough when the others only fail.
- On 2026-12-09 GSBWIFI answered 204 on `generate_204` after the internet session was ended; connected may be reported while logged out until the network starts to redirect or stays silent; set `portal.test_urls` to check more than one address.
- On 2026-12-12, after a logout, GSBWIFI accepted TCP for the HTTP probe but never answered, while the portal answered over HTTPS; this is the silent-probe case above, and `once` logged in by itself in that state the same day. An upstream outage while logged in looks the same, which is why those logins are bounded.
- 401, failure redirects and rejection text are `invalid_credentials`; an unknown 200 or a 403 is `login_failed` and is retried.
- Another auto-login tool on the same machine (for example the removed Python implementation) ignores `run.lock`; never run one beside this app.

---

## 5. How to Test

- `go test -race -count=1 ./internal/daemon/ ./internal/portal/ ./internal/plugin/`
- Manual (with Mefamex): `gsbwifi-alive check --test-login`, then `gsbwifi-alive run` and watch `status`.

---

## 6. Related Files

- `internal/netinfo/` - optional SSID reading per OS (read-only).
- `internal/daemon/` - loop, cycle, backoff, credential suspension, state.
- `internal/daemon/outage.go`, `events.go`, `history.go` - outage end, network change, resume, daily totals.
- `internal/daemon/silent_portal.go` - timed-out probe + reachable portal decision and its limits.
- `internal/portal/check.go`, `reachable.go`, `login.go`, `client.go`, `errors.go` - HTTP side.
- `internal/plugin/status.go`, `lock.go` - status contract, single-run lock.
- `internal/cli/cmd_run.go`, `cmd_once.go`, `cmd_launch.go` - entry points; `cmd_launch_reask.go` - ask again on rejected credentials.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-1, V-3, V-8, D-14
- **Open tasks:** "OS verification" and "Resume after sleep" in `docs/TODO.md`
- **History:** `docs/TODO.DONE.md`
