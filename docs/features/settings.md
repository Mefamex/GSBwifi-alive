# Settings

> **What It Does:** Lets the user save the T.C. Kimlik No and password once (`settings set`, or automatically on first double click) and inspect the configuration safely.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `aff5eff`  
> **Verification command:** `go test -count=1 ./internal/config/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Secrets only in `config_dir/.env` or `GSBWIFI_TC_KIMLIK` / `GSBWIFI_SIFRE`; never in `config.yaml`, logs, output or the repo.
- Never read `.env` from the current working directory.
- Never echo the password (`*` per character); ask twice in a terminal.
- Keep credentials as `logx.Secret`; call `Reveal()` only for login, validation and masking.
- One `.env` parser/writer: `internal/config/dotenv.go`.

---

## 2. How It Works

1. Precedence: `GSBWIFI_*` environment > `config_dir/.env` > `config.yaml` > defaults.
2. `settings set` prompts (or takes `--tc` / `--tc-stdin`, `--password-stdin`, `--password`; with both stdin flags the number is the first line), validates the TC checksum, keeps unrelated `.env` keys (and supports inline `#` comments after quoted values), writes atomically with `0600` (`config_dir` `0700`).
3. `settings set <key> <value>` and `settings set <key>=<value>` atomically update non-secret keys in `config.yaml` (including `portal.test_urls`), rejecting invalid values and secret keys without touching the file; `settings keys [--json]` lists all editable keys.
4. `settings show [--json] [--defaults]` prints masked values, problems and the next command; `settings init` writes a `config.yaml` template; `settings path` prints locations; `open [config|logs|state]` opens the directory in the OS file manager.
5. Double click without credentials runs the same setup, tries the credentials once on the portal (asks again if rejected, continues if the portal is unreachable), then `run` ([`double-click-launch`](./double-click-launch.md)).

---

## 3. Settings and Environment Variables

Editable keys with their type and `GSBWIFI_*` name: `gsbwifi-alive settings keys` (`internal/config/edit_keys.go`). Values and defaults: `config.example.yaml`; credentials: `.env.example`. `GSBWIFI_CONFIG` or `--config` selects another `config.yaml`; `.env` is then read beside it, while the state and log folders stay the same. A test checks that every `plugin.yaml` `config_schema` name is read by `internal/config/env.go`; `GSBWIFI_TEST_URLS` and `GSBWIFI_CONFIG` are not in that schema.

---

## 4. Limits and Gotchas

- `settings show` exits with 0 even when credentials are missing; `show --json` has `valid`, `tc_kimlik_set` and `password_set`, never the values. `settings init` leaves an existing file alone without `--force`.
- `settings set` with only `--tc` or only a password keeps the other saved value. Placeholder values (`BURAYA_...`, `<...>`, `CHANGE_ME`) are refused.
- `settings set <key> <value>` updates existing `config.yaml` files in place via YAML AST, preserving comments, unknown keys, and key order. Missing files are created from defaults.
- On POSIX a warning is logged when `.env` or `config.yaml` is readable by other users.
- Windows: `0600` is not a real ACL; `settings set --harden-acl` applies `icacls <env> /inheritance:r /grant:r "%USERNAME%:R,W"` on Windows (and `0600` on POSIX); a warning is printed when secrets leave `%APPDATA%` without `--harden-acl`.
- `--password` can reach shell history and `ps`; listed last in help.
- `config` remains a compatibility alias of `settings`; deprecated V-4 hidden flags (`--tc-kimlik`, `--kimlik`, `--sifre`) were removed.

---

## 5. How to Test

`go test -count=1 ./internal/config/ ./internal/cli/`; manual: `gsbwifi-alive settings set` then `gsbwifi-alive settings show`.

---

## 6. Related Files

- `internal/config/` - load, `config_file.go`, `edit.go`, `edit_node.go`, `edit_keys.go`, `env.go`, `dotenv.go`, `validate.go`, `paths.go`.
- `internal/cli/settings*.go`, `cmd_open.go`, `prompt.go`, `masked*.go` (`*` entry with Backspace and Ctrl+U), `cmd_launch.go`, `cmd_launch_setup_check.go` (trial login after setup).

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-1, V-4
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md`
