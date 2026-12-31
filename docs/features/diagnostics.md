# Diagnostics

> **What It Does:** Produces logs a friend can send and the maintainer can read to find where a problem is, without leaking credentials or personal data.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `aff5eff`  
> **Verification command:** `go test -count=1 ./internal/logx/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never log credentials, T.C. Kimlik No, cookies, tokens, response bodies or raw transport errors; only fixed `error_code` / `reason` labels.
- Never ask a user for `.env`; ask for `logs inspect --json` or `logs --export`; both hide Wi-Fi names, user folders and addresses.
- Log keys, JSON fields and error codes stay English; user-facing text stays Turkish.

---

## 2. How It Works

- `slog` text lines (`key=value`) to a rotating file (5 MB x 5); console shows a human summary plus warn/error (`-v` / `--log-level debug` for all).
- A healthy cycle writes one INFO line; problems keep their detail. Each cycle carries `cycle_id`, `phase`, durations, `error_code`, `reason`, `http_status`, hosts and SSID fields.
- `logs --tail N`, `logs inspect` (outages, filters, findings, recommendations, `--json`), `logs export --level standard|strict --yes` (and `logs --export --redact-level ...`).
- `check` (alias `doctor`) reports configuration, SSID, one connectivity check, and the quota saved by `run`; it does not log in and never writes `state.json`. `--test-login` sends one real login, `--test-logout` ends the internet session; `--json` prints the report (`paths`, `config_ok`, `portal_state`, `internet_online`, `error_code`, `test_login`, `test_logout`, `quota_packages`, `quota_error` and others).
- `check` exit codes: 0 online or test ok, 1 configuration that cannot be loaded, a login or logout test with an invalid configuration (such as missing credentials) or without a usable portal client, or a failed logout test, 2 failed login test, 3 no internet session.

---

## 3. Settings and Environment Variables

`log_level` / `GSBWIFI_LOG_LEVEL`, `--log-level`, `-v` / `--verbose`.

---

## 4. Limits and Gotchas

- [`./logging.md`](./logging.md) is the full reference (schema, phases, error table, workflow).
- `logs --tail` prints the raw local log (it can contain Wi-Fi names); share only `logs inspect --json` or an export.
- `logs inspect` reports `(henüz log dosyası yok)` on the default path (empty JSON with `--json`, exit 0); an explicit missing `--file` (including `gsbwifi-alive.log`) prints a Turkish error and exits with 1.
- `update not installed` and `update rolled back` lines log classified `reason` tokens instead of raw error text.
- `logs export` reads at most the newest 10 MB, writes `gsbwifi-alive-support-<time>.zip` into the current folder unless `--out` is given, and shows a preview before asking; without a terminal it needs `--yes`.

---

## 5. How to Test

`go test -count=1 ./internal/logx/ ./internal/cli/`; manual: `gsbwifi-alive logs inspect`.

---

## 6. Related Files

- `internal/cli/cmd_check.go`, `cmd_check_steps.go`, `cmd_check_report.go`, `cmd_check_quota.go` - `check` / `doctor`.
- `internal/logx/` - logger, rotate, secret, redact, export, analyze_*.
- `internal/cli/cmd_logs.go`, `cmd_logs_inspect.go`, `runtime_logging.go`.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-9, V-10
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md`
