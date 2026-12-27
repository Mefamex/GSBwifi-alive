# Usage history

> **What It Does:** Shows today's and yesterday's outages, offline time, logins and quota use in `status`, and estimates when the quota will run out.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-27, commit `0aea0a4`  
> **Verification command:** `go test -count=1 -run 'History|Forecast|Outage|Day' ./internal/plugin/ ./internal/daemon/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Only `run` writes `history.json`; `once` and `check` may run beside it.
- The data stays on the computer; it holds no network names, addresses or credentials.
- Do not count sleep or time away from the target network as offline time.
- Do not show a forecast from less than 12 hours of data.

---

## 2. How It Works

- **Daily totals:** `run` keeps today's row in `history.json`: checks, outages, offline seconds, logins, quota used. 31 days are kept. `status` prints the rows `bugün` and `dün`.
- **Daily summary:** at the first check or quota read of the next recorded day the finished day is logged once (`phase=daily_summary`).
- **Outage end:** when the internet is back, one `connection restored` line (`phase=outage`) gives start, duration, failed checks and first error; `logs inspect` lists the outages.
- **Forecast:** quota reads of the last 3 days are kept. Average use = quota spent divided by time, starting again after a renewal. `daily_usage_mb` and `estimated_empty_at` are added to each package in `status --json` and `quota --json`.
- **Warnings:** in the log and the `run` window, at most once a day: the quota is expected to end before `end_date`, or it is used up ("kota bitti").

---

## 3. Settings and Environment Variables

None. File: `history.json` in `state_dir`.

---

## 4. Limits and Gotchas

- A gap of more than 20 minutes between two checks counts as sleep, not as offline time.
- Outages shorter than `check_interval` can be missed.
- The file is saved when something other than the check counter changes, so `checks` in it can lag behind.
- Daily quota use is taken from the largest package; use while `run` was closed over midnight is not assigned to a day.
- An average below 1 MB a day gives no forecast; an end more than 366 days away gives only `daily_usage_mb`.
- An unreadable `history.json` is reported in the log and started again.

---

## 5. How to Test

Verification command above. Live steps: "Daily summary" and "End of an outage" in `docs/TODO.md`.

---

## 6. Related Files

- `internal/plugin/history.go` - file format, daily totals, forecast.
- `internal/daemon/history.go`, `outage.go`, `events.go` - recording, outage and resume lines, warnings.
- `internal/cli/quota_forecast.go`, `cmd_status.go` - text for the user.

---

## 7. Links

- **Decisions:** `docs/ASK.md` D-20
- **Open tasks:** "Daily summary", "End of an outage" and "Resume after sleep" in `docs/TODO.md`
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
