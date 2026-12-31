# Logging

> **What It Does:** Defines the local structured log format, rotation, phase/error/reason schema, `logs inspect` diagnosis workflow, and safe anonymized sharing (`logs export` / `logs --export`).  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `aff5eff`  
> **Verification command:** `go test -count=1 ./internal/logx/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

Never logged:

- `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE`, portal password, generated form bodies, session cookies, `JSESSIONID`, `Authorization`, tokens, API keys, private keys.
- Portal response bodies; login/logout response bodies; CAPTCHA/OTP challenges are detected, not printed or solved.
- Checksum-valid T.C. Kimlik No values are masked. Obvious `password`, `sifre`, `secret`, `token`, `authorization`, `cookie`, `jsessionid`, `sessionid`, `api_key`, `private_key`, `GSBWIFI_SIFRE`, `GSBWIFI_TC_KIMLIK` key=value forms are redacted in `logs inspect`.
- Application logs do not print raw `portal.Error.Err` or raw update error text; they print classified `error_code`, `reason`, `http_status`, `phase`, host-only fields, and path-only fields (`redirect_path`, `location_path`) without query or fragment.

---

## 2. How It Works

### Where logs live

```bash
gsbwifi-alive paths --json
gsbwifi-alive open logs
gsbwifi-alive logs --tail 100
gsbwifi-alive logs inspect
```

The active file is `gsbwifi-alive.log`. Rotated siblings are `gsbwifi-alive.log.1`, `.2`, `.3`, `.4`. Rotation is **5 MB per file × 5 files** in total, the active one included. Logs are local, RFC3339 timestamped, `0600`, and UTF-8.

The console (stderr) shows warnings and errors only, in a short form: time, level and message, then one value per line. Fields that only matter in the file (app, version, OS, cycle ids, durations) are left out, and so is the repeated `connectivity cycle` summary. `-v` or `--log-level debug` shows every record with every field. In a `run` window the quota warnings are left to the Turkish notice. The file keeps every record on one `key=value` line.

### Common log fields

Every `logx.Setup` record has `app`, `version`, `os`, `arch`, `component`, `time`, `level`, `msg`. `component` is the command that writes the log: `run`, `once`, `check` or `logout` (other commands write no log).

Cycle fields:

| Field | Meaning |
| :--- | :--- |
| `cycle_id`, `cycle_seq` | Correlate all lines from one daemon check; `cycle-N`. |
| `phase` | `cycle_started`, `ssid`, `portal_check`, `portal_check_skipped`, `login`, `verify`, `quota`, `status_write`, `cycle_finished`, `next_cycle`, `resume`, `outage`, `daily_summary`, `history`, `check_started`, `config`, `check_finished`, `test_login`, `test_logout`, `logout_started`, `logout`; start and end of a command: `run_started`, `daemon_init`, `portal_client_init`, `replace_stop`, `update_check`, `update_apply`, `run_error`, `run_returned`. |
| `check_id` | Correlates the lines of one `check` command. |
| `state` | `connected`, `login_in_progress`, `captcha_required`, `login_failed`, `disconnected`. |
| `check_status`, `verify_status`, `verify_attempts` | What `CheckInternet` saw before/after login and how many verification probes ran. |
| `duration_ms` (every phase), `login_duration_ms` (verify) | Timing in milliseconds. |
| `error_code` | Stable classified error (`timeout`, `network_error`, `tls_error`, `cross_host_redirect`, `invalid_credentials`, `captcha_required`, `http_error`, `ssid_lookup_failed`, `not_on_target_network`, `status_write`, `login_failed`, ...). |
| `reason` | Safe finer-grained reason (`dns`, `connection_refused`, `connection_reset`, `network_unreachable`, `tls_certificate`, `tls_hostname`, `http_4xx`, `http_5xx`, `portal_rejected_credentials`, `captcha_or_otp`, `login_not_effective`, `unexpected_check_status`, `permission_denied`, `disk_full`, `file_locked`, `io_error`, ...). |
| `http_status` | HTTP status number when known; response body is never logged. |
| `portal_host`, `location_host` | Host names only; URL query/fragment/body are not logged. An export keeps these host names. |
| `redirect_path`, `location_path` | Path only (no query, fragment, host, or credentials) logged on `reason=login_not_effective` to diagnose accepted logins that stayed on the captive portal. |
| `current_ssid`, `target_ssid` | Optional SSID filter details; `target_ssid_filter` shows whether filtering is active. Runtime logs may contain SSID; use `logs --export` for sharing. |
| `on_target_network`, `internet_online`, `running`, `check_interval_seconds`, `check_interval_ms` | Runtime/network state. |
| `backoff_multiplier`, `failures`, `delay_ms`, `next_check_at` | Retry/backoff scheduling. |
| `last_error`, `reason`, `verify_status`, `check_status`, `error_code` | Final problem localization. |
| `probe_ms` | Connectivity probe time on the cycle summary line. |
| `web_session` | `phase=quota`: `reused` (kept portal cookie still valid, no login), `relogin` (kept cookie expired or given up, new login), `login` (first read of this `run`), `none` (no login needed), `unknown` (provider cannot tell). |
| `remaining_mb` | `phase=quota`: remaining/total MB per package, e.g. `Total 9980.81/32768.00`. |
| `previous_ssid`, `current_ssid` | `msg="network changed"`: the Wi-Fi network changed since the last known one. |
| `day`, `checks`, `outages`, `offline_seconds`, `logins`, `quota_used_mb` | `phase=daily_summary`: totals of a finished day, written at the first check or quota read of the next recorded day. Outages shorter than `check_interval` can be missed; sleep is not counted. |
| `started_at`, `offline_seconds`, `failed_checks`, `first_error_code`, `logged_in` | `phase=outage`, `msg="connection restored"`: one line when the internet is back (`run` only). Sleep is not counted in `offline_seconds`. |
| `late_seconds`, `due_at` | `phase=resume`: the check ran at least 30 s late (sleep or clock change), which explains a gap in the log. |

A healthy check writes one INFO line (`connectivity cycle`). `cycle started`, `connectivity check completed` and `next cycle scheduled` are DEBUG for healthy checks; the last two stay INFO when something is wrong. A check cut off because the program is stopping is neither logged as a problem nor counted as an outage; `state.json` keeps the last real result.

### Diagnostic command

```bash
# Local rotated logs
gsbwifi-alive logs inspect

# Friend-supplied file
gsbwifi-alive logs inspect --file /path/to/gsbwifi-alive.log
gsbwifi-alive logs inspect --file /path/to/friend.log --json

# Filters
gsbwifi-alive logs inspect --component run
gsbwifi-alive logs inspect --phase login
gsbwifi-alive logs inspect --error-code invalid_credentials
gsbwifi-alive logs inspect --level WARN
gsbwifi-alive logs inspect --recent 50
gsbwifi-alive logs inspect --max-bytes 10000000
```

`logs inspect` prints:

- time range
- levels, components, states, error codes, reasons (`--json` also has phases and messages)
- **outages** of `run`: start, end, duration, failed checks, first error code (`outages` in `--json`); not affected by the filters
- **problem localization** (`component`, `phase`, `cycle_id`, `error_code`, `reason`, `state`, `msg`); the lines of one check are one entry and `satır` (`lines`) says how many they were; the text shows the last 20, `--json` up to `--recent`
- recent problems (`recent_errors`, `--json` only)
- top repeated values
- recommendations

If a friend sends only `gsbwifi-alive.log`, include rotated `.1`...`.4` when the problem may have rotated. If `--file` points to `gsbwifi-alive.log`, rotated siblings are included. A single custom `.log` file is read alone.

Skipped quota refreshes (`quota refresh skipped`, normal away from GSBWIFI) are not listed as problems.

When no log file exists yet on the default path, `logs inspect` prints `(henüz log dosyası yok)` (or an empty JSON object with `--json`) and exits with 0. An explicit missing `--file` (including `gsbwifi-alive.log`) prints a Turkish error and exits with 1.

---

## 3. Settings and Environment Variables

To set detail:

```yaml
log_level: debug   # debug | info | warn | error
```

or:

```bash
GSBWIFI_LOG_LEVEL=debug gsbwifi-alive run
gsbwifi-alive check --log-level debug
gsbwifi-alive once --log-level debug
```

`debug` adds source file/line. `warn` + `error` reduce output; `debug` is best for diagnosing a reproducible issue.

---

## 4. Limits and Gotchas

### What happens on common problems

| Problem | What to look for | Typical fix |
| :--- | :--- | :--- |
| `invalid_credentials` / `reason=portal_rejected_credentials` | `phase=login`, `portal_host`; failure redirect or rejection text. A 401 answer has `http_status=401` and `reason=http_4xx` | Check `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE`, `settings show`, re-save `settings set`; never share `.env`. |
| `login_failed` / `reason=unrecognized_login_response` | `phase=login`, `http_status=0`: a 200 answer without a known text. A 403 answer has `http_status=403` and `reason=http_4xx` | Not a confirmed password rejection, so automatic login keeps retrying with backoff. If it repeats, check `portal.success_text` and the portal page; send `logs inspect --json`. |
| `quota_error` in `status` / `check` | `phase=quota`, `quota_stale=true`, `last_quota_check_at` | Quota is refreshed every 15-30 minutes (random) only while `run` is open; last known packages are kept. `quota_unsupported` means the running build has no quota provider. Run `gsbwifi-alive quota` for a live read. |
| `http_error` / `reason=quota_page_unrecognized` | `phase=quota`, `http_status=0`, `quota_error=http_error` | The portal quota page or a value on it was not understood (changed layout, or wording such as "unlimited"); no page text is logged. Login and internet are not affected and the last known quota is kept. Run `gsbwifi-alive quota`; if it repeats, report the page wording without personal data. |
| `quota_error=invalid_credentials` while `connected` / `reason=credentials_rejected` | `phase=quota`: one `quota refresh failed`, one stop notice, then `quota refresh skipped: login is suspended` (debug) | The portal rejected the credentials for the quota read, or automatic login was already stopped; the internet still works. No credentials are sent for the quota until they change. Re-save `settings set`; `run` picks it up on the next check. If the credentials are correct, restart `run` to try again. `reason=config_reload_failed` (debug, `phase=login`, once per change) means the changed configuration could not be loaded: check `config.yaml` and `.env`. |
| `quota_error=captcha_required` while `connected` / `reason=captcha_repeated` | `phase=quota`, stop notice after 3 CAPTCHA answers in a row | Open the portal in a browser, complete the verification, then restart `run`. The internet connection is not affected. |
| `captcha_required` / `reason=captcha_or_otp` | `phase=login`, `check_status=portal_login_needed`, backoff | Open portal manually; complete CAPTCHA/OTP; no auto-solving. Do not retry aggressively. |
| `timeout` | `phase`, `duration_ms`, `reason=timeout` | Check Wi-Fi/router, test_url + portal reachability, portal slowness; check `check_interval`. |
| `timeout`, then `reason=silent_probe_portal_reachable` | `phase=portal_check`, `portal_host` | Normal after a logout: the network drops HTTP instead of redirecting, the portal is up, so a login follows. `reason=silent_login_paused` (debug) means 3 such logins did not help; the next one is at most 15 minutes away. |
| `network_error` | `reason=dns|connection_refused|connection_reset|network_unreachable|connection_closed`, `phase`, `check_status` | DNS/router, IPv4/IPv6, VPN/proxy, captive portal interception, portal host. |
| `tls_error` | `reason=tls_certificate|tls_hostname`, `portal_host` | System clock, certificate chain, hostname, corporate TLS inspection. Never disable TLS verification. |
| `cross_host_redirect` | `location_host`, `portal_host`, `login_url`, `test_url` | Correct `login_url` to configured portal host; investigate redirects; cross-host redirects are not followed. |
| `http_error` | `http_status`, `reason=http_4xx|http_5xx`, `phase`, `check_status`, `location_host` | Compare portal/test URLs in browser; inspect server/portal status; invalid portal responses. |
| `login_failed` + `verify_status` | `phase=verify`, `verify_status`, `location_host`, `redirect_path`, `location_path`, `error_code`, `reason=login_not_effective` | Login POST may be accepted but internet check still portal/disconnected; verify portal session, success_text, captive portal. |
| `not_on_target_network` | `on_target_network=false`, `current_ssid`, `target_ssid`, `error_code`, `reason` | Correct `target_ssid`, Wi-Fi permission, SSID name; or remove `target_ssid`. Portal detection does not require SSID. |
| `status_write` | `phase=status_write`, `reason=permission_denied|disk_full|file_locked|io_error`, `state_path` | Check `paths`, directory permissions, disk, antivirus/locks. |
| `disconnected` | `check_status`, `check_stage`, `reason`, `on_target_network`, `internet_online` | Determine offline vs portal vs filter; run `check`. |
| `captive portal detected` | `check_status=portal_login_needed`, `portal_host`, `location_host`, `cycle_id` | Follow `phase=login` + `phase=verify`. |

### Safe sharing

1. Prefer:

```bash
gsbwifi-alive logs inspect
gsbwifi-alive logs inspect --json
gsbwifi-alive logs inspect --file gsbwifi-alive.log
```

2. For a sanitized support bundle (`summary.txt` with version and settings, the log files under `logs/`):

```bash
gsbwifi-alive logs export --level standard --yes
gsbwifi-alive logs export --level strict --yes --out destek.zip
gsbwifi-alive logs --export --redact-level standard
```

`logs inspect` removes obvious passwords/tokens/cookies/authorization values and checksum-valid T.C. Kimlik No values, and replaces Wi-Fi names, user folder names, IP/MAC and e-mail addresses with per-report codes. `logs --export` additionally applies strict/standard anonymization for SSID/BSSID/MAC/IP/email/hostname/user/local literals + known secrets. **Do not send `.env`, `config.yaml` secrets, screenshots of credentials, raw portal responses, or raw logs if leakage is suspected.**

---

## 5. How to Test

Verification command above; manual: `gsbwifi-alive logs inspect`.

---

## 6. Related Files

- `internal/logx/logger.go`, `console.go`, `secret.go`, `rotate.go`, `export.go`, `export_zip.go`, `redact.go`
- `internal/logx/analyze*.go` (`analyze_outages.go`), `internal/cli/cmd_logs.go`, `internal/cli/cmd_logs_inspect.go`
- `internal/daemon/cyclelog.go`, `portal_steps.go`, `events.go`, `outage.go`, `history.go`
- `internal/portal/check.go`, `login.go`, `reason.go`
- `internal/cli/cmd_check.go`, `cmd_once.go`, `cmd_run.go`, `cmd_logout.go`, `settings*.go`

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-9, V-10, [`docs/ASKED/console-output.md`](../ASKED/console-output.md)
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
