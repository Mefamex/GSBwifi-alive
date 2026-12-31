# Command line

> **What It Does:** Gives terminal users one binary with Turkish help and output, stable exit codes, and small helper commands (`open`, `paths`, `version`).  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `bfee28b`  
> **Verification command:** `go test -count=1 ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- User-facing text is Turkish; log keys, JSON fields and error codes are English.
- Legacy aliases (`--daemon/-d`, `--once/-o`, `--status/-s`, `--logout/-l`, `--config/-c`, `--version/-V`), `config` and `doctor` are contractual; do not remove them without a decision.
- Every configuration error ends with the command that fixes it.
- `run` is a foreground command; no text may promise background work.

---

## 2. How It Works

- `internal/cli/app.go` dispatches the first argument: `run`, `stop`, `once`, `status`, `logout`, `check` (`doctor`), `quota`, `paths`, `open`, `logs`, `config` / `settings`, `version`, `update`, `self-test`, `help`. No argument: see [`double-click-launch`](./double-click-launch.md).
- `help <command>` and `<command> --help` print the same table (`usage_commands.go`). An unknown command prints the nearest match, if there is one, and exits with 1.
- `-v` / `--verbose` works anywhere in the line and mirrors the file log to the console; `--log-level debug` (`run`, `once`, `check`, `logout`) does the same with more detail.
- `once` does one check, logs in if the portal asks, and prints the status (`--json`). In a terminal it asks for missing credentials, except with `--json`.
- `open [config|logs|state]` creates the folder if needed and opens it in the file manager (default `config`).
- `paths` prints the folders and files; `version` prints version, commit, build date and Go version; `version --json` and `version --check` add JSON and an update check.
- `self-test` (`--json`) checks the program offline in a temporary folder and exits with 0 or 1; it reads the settings only with `--settings`.
- **Exit codes:** 0 success or connected; 1 configuration, I/O, unknown command or general error; 2 `login_failed` or `captcha_required`; 3 not connected; 6 `stop` found nothing running.

---

## 3. Settings and Environment Variables

`GSBWIFI_CONFIG` / `--config` for another `config.yaml`; `GSBWIFI_LOG_LEVEL` / `--log-level`.

---

## 4. Limits and Gotchas

- A command after a legacy flag (`--config x status`) is refused instead of running a login; `--config` comes after the command.
- A legacy line without an action, such as `--config x`, runs `once`, as the Python client did.
- `status` exits with 0 whenever it can read the state; use the JSON fields, not the exit code. `once` and `check` have meaningful exit codes.
- `open` needs `xdg-open` on Linux.
- Known gaps in the rules of section 1: a wrong `--log-level`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_UPDATE_CHECK` or `GSBWIFI_AUTO_UPDATE` value gives an English message without a fixing command.

---

## 5. How to Test

`go test -count=1 ./internal/cli/ ./internal/open/`; manual: `gsbwifi-alive help`, `gsbwifi-alive help check`, `gsbwifi-alive stat` (suggests `status`).

---

## 6. Related Files

- `internal/cli/app.go`, `flags.go` - dispatch, legacy flags, exit codes.
- `internal/cli/usage.go`, `usage_commands.go` - help, suggestions.
- `internal/cli/cmd_once.go`, `cmd_open.go`, `cmd_paths.go`, `cmd_version.go`, `buildmeta.go` - commands.
- `internal/open/` - file manager per OS.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-4, V-9, D-19
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
