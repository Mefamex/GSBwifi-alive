# Status contract

> **What It Does:** Gives other programs (NerveDispatch, wifiSentinel) a stable, local JSON view of the connection, the file paths, and ready actions.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `bfee28b`  
> **Verification command:** `go test -count=1 ./internal/plugin/ ./internal/config/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- `schema_version` stays 1: add fields, never remove or rename them; states stay canonical lowercase.
- Never write the T.C. Kimlik No, the password, cookies or portal page text into the output (`internal/daemon/state_secrets_test.go` covers the credentials).
- `status` sends no network request.
- Never tell consumers to trust `state` alone; see the health rule below.
- `details.current_ssid` and `details.target_ssid` are untrusted text (`details.untrusted_fields`).

---

## 2. How It Works

1. `run` writes `state.json` atomically after each check, and `login_in_progress` before a login. `once` writes it only when no `run` is open, `logout` marks it `disconnected` in the same case, `check` never writes it. A `run` started while `once` still works keeps its file.
2. `status --json` reads it and adds what is only known now: `running` (the PID is alive and the run lock is held), `details.quota_stale`, and `details.stale`.
3. **Stale:** the process is not alive (or no `run` holds the lock) and `last_check_at` is missing or older than `max(3 * check_interval, 180 s)`. Then `state` is `disconnected`, `last_error` empty, `internet_online` false.
4. **Login by another process:** `once` and `check --test-login` announce it in `login-<pid>.json` (PID and start time only); while that process lives, at most 5 minutes, `status` reports `login_in_progress`.
5. **Health rule for consumers:** healthy only when `running` is true, `details.stale` is false and `state` is `connected`. Do not switch networks during `login_in_progress`.

| Field | Meaning |
| :--- | :--- |
| `schema_version`, `version` | Contract version, version of the program that saved the status |
| `running`, `state`, `last_check_at`, `last_error` | Live process, last state, time of the last check, classified error |
| `details.internet_online`, `on_target_network`, `current_ssid`, `target_ssid` | Result of the last check |
| `details.last_login_at` | Last login verified by a check |
| `details.pid`, `os`, `arch`, `stale`, `untrusted_fields` | Process and freshness |
| `details.quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error` | Last quota read ([`quota-logout`](./quota-logout.md)) |

`state`: `connected`, `portal_login_needed`, `login_in_progress`, `captcha_required`, `login_failed`, `disconnected`. `last_error`: empty, `tls_error`, `timeout`, `cross_host_redirect`, `invalid_credentials`, `login_failed`, `captcha_required`, `http_error`, `network_error`.

`paths --json`: `schema_version`, `app`, `version`, `os`, `arch`, `config_dir`, `log_dir`, `state_dir`, `config_file`, `env_file`, `lock_file`.

`plugin.yaml` declares `status_cmd`, `paths_cmd`, `settings_cmd`, `config_schema`, and the actions `login-now` (`once`), `quota`, `logout`, `export-logs`.

---

## 3. Settings and Environment Variables

`plugin.yaml` `config_schema` lists the `GSBWIFI_*` names NerveDispatch can set. In wifiSentinel: `portal_helper_status_cmd` or `WIFISENTINEL_PORTAL_HELPER_STATUS_CMD`.

---

## 4. Limits and Gotchas

- `portal_login_needed` is part of the contract, but the program currently never saves it: a found portal goes straight to `login_in_progress`.
- `state.json` on disk can say `running: true` after a crash; use the command, not the file.
- The web login of `quota`, `logout`, `check --test-logout` and the quota refresh is not reported as `login_in_progress`.
- `plugin.yaml` lists only `linux` until the other systems are tested on real devices; its commands are relative to the unpacked release folder.

---

## 5. How to Test

Verification command above. Manual: `gsbwifi-alive status --json` with `run` open and after it stopped.

---

## 6. Related Files

- `internal/plugin/status.go`, `paths.go`, `login_marker.go`, `quota.go` - JSON types, stale rule, login announcement.
- `internal/cli/cmd_status.go`, `cmd_status_update.go`, `cmd_paths.go` - commands.
- `internal/daemon/state.go` - writing `state.json`.
- `plugin.yaml`, `internal/config/plugin_yaml_test.go` - manifest and its test.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-8, D-13
- **Open tasks:** "wifiSentinel reads the portal helper during a login" in `docs/TODO.md`
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
