# Settings

> **What It Does:** Lets the user save the T.C. Kimlik No and password once (`settings set`, or automatically on first double click) and inspect the configuration safely.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-12, commit `5254e6f`  
> **Verification command:** `go test -count=1 ./internal/config/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Secrets only in `config_dir/.env` or `GSBWIFI_TC_KIMLIK` / `GSBWIFI_SIFRE`; never in `config.yaml`, logs, output or the repo.
- Never read `.env` from the current working directory.
- Never echo the password; ask twice in a terminal.
- Keep credentials as `logx.Secret`; call `Reveal()` only for login, validation and masking.
- One `.env` parser/writer: `internal/config/dotenv.go`.

---

## 2. How It Works

1. Precedence: `GSBWIFI_*` environment > `config_dir/.env` > `config.yaml` > defaults.
2. `settings set` prompts (or takes `--tc`, `--password-stdin`, `--password`), validates the TC checksum, keeps unrelated `.env` keys, writes atomically with `0600` (`config_dir` `0700`).
3. `settings set <key> <value>` and `settings set <key>=<value>` atomically update non-secret keys in `config.yaml` (including `portal.test_urls`), rejecting invalid values and secret keys without touching the file; `settings keys [--json]` lists all editable keys.
4. `settings show [--json] [--defaults]` prints masked values, problems and the next command; `settings init` writes a `config.yaml` template; `settings path` prints locations; `open [config|logs|state]` opens the directory in the OS file manager.
5. Double click without credentials runs the same setup, tries the credentials once on the portal (asks again if rejected, continues if the portal is unreachable), then `run`.

---

## 3. Settings and Environment Variables

All `config.yaml` keys and `GSBWIFI_*` names: `config.example.yaml`, `.env.example`, `plugin.yaml` `config_schema` (test keeps them in step with `config/env.go`).

---

## 4. Limits and Gotchas

- Windows: `0600` is not a real ACL; README documents `icacls` (X-3, closed 2026-12-11; automatic `icacls` is in the backlog); a warning is printed when secrets leave `%APPDATA%`.
- `--password` can reach shell history and `ps`; listed last in help.
- `config` is a hidden alias of `settings`; hidden flags `--tc-kimlik`, `--kimlik`, `--sifre` remain for one version (V-4).

---

## 5. How to Test

`go test -count=1 ./internal/config/ ./internal/cli/`; manual: `gsbwifi-alive settings set` then `gsbwifi-alive settings show`.

---

## 6. Related Files

- `internal/config/` - load, `config_file.go`, `edit.go`, `edit_keys.go`, `env.go`, `dotenv.go`, `validate.go`, `paths.go`.
- `internal/cli/settings*.go`, `cmd_open.go`, `prompt.go`, `cmd_launch.go`, `cmd_launch_setup_check.go` (trial login after setup).

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-1, V-4
- **Open tasks:** N-1 (hidden aliases removed after the next release), Windows ACL backlog item in `docs/TODO.md`
- **History:** `docs/TODO.DONE.md`
