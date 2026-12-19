# Diagnostics

> **What It Does:** Produces logs a friend can send and the maintainer can read to find where a problem is, without leaking credentials or personal data.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-19, commit `cb8524a`  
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
- `doctor` aliases `check` for quick diagnostics parity with `wifiSentinel`.

---

## 3. Settings and Environment Variables

`log_level` / `GSBWIFI_LOG_LEVEL`, `--log-level`, `-v` / `--verbose`.

---

## 4. Limits and Gotchas

[`./logging.md`](./logging.md) is the full reference (schema, phases, error table, workflow).

---

## 5. How to Test

`go test -count=1 ./internal/logx/ ./internal/cli/`; manual: `gsbwifi-alive logs inspect`.

---

## 6. Related Files

- `internal/logx/` - logger, rotate, secret, redact, export, analyze_*.
- `internal/cli/cmd_logs.go`, `cmd_logs_inspect.go`, `runtime_logging.go`.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-9, V-10
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md`
