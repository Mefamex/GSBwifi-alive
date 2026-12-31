# Double-click launch

> **What It Does:** Lets a user without terminal knowledge start the program by double click: it asks for missing credentials once, then keeps the session alive while the window is open.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `bfee28b`  
> **Verification command:** `go test -count=1 -run 'Launch|Reask|Setup|Prompt' ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never install a service or autostart entry; closing the window must stop the program (`docs/ASKED/no-os-service.md`).
- Launchers call the binary without arguments; do not add `run`, it would skip the first setup flow (`docs/ASK.md` A-1).
- Never show the typed password; ask for it twice.
- Do not ask again for credentials that come from environment variables: they override `.env`.

---

## 2. How It Works

1. A launcher (`gsbwifi-alive.cmd`, `gsbwifi-alive.command`, or `gsbwifi-alive.desktop` with `gsbwifi-alive-launcher.sh`) starts the binary in its own folder in a terminal. If the binary is missing (on Linux and macOS also: not executable), it prints a Turkish message with the fix.
2. No arguments and a terminal: `cmdInteractiveLaunch`. Missing credentials are asked and saved to `.env`.
3. Right after this first setup the credentials are tried on the portal; a rejection asks again (at most 3 times), an unreachable portal is reported and the program continues.
4. Then `run --replace` starts, so a second double click takes over from the first window ([`single-instance`](./single-instance.md)).
5. The window prints one line per check. If the portal rejects the credentials later, it asks for them again in place.
6. An automatic update restarts the program in the same window ([`update-check`](./update-check.md)).
7. At the end the launchers wait for a key or Enter; `gsbwifi-alive.exe` opened from Explorer waits by itself.

---

## 3. Settings and Environment Variables

None of its own; uses the default config folder, or the one of `GSBWIFI_CONFIG`. `GSBWIFI_TC_KIMLIK` and `GSBWIFI_SIFRE` skip the questions.

---

## 4. Limits and Gotchas

- No arguments without a terminal (pipe, CI, raw Linux binary from a file manager) prints a hint to use the launchers and exits with 1.
- Binaries are not code-signed: SmartScreen and Gatekeeper warn (offline, before the portal login, Windows says SmartScreen cannot be reached and offers "Run"); `.command` and `.desktop` need the executable permission, `.desktop` may need desktop trust.
- Double click verified on Windows 11 (2026-12-30); macOS and Linux desktops are not verified yet.

---

## 5. How to Test

Verification command above. Manual, per OS: the steps of "OS verification" in `docs/TODO.md`.

---

## 6. Related Files

- `launchers/` - the four launcher files, packed by `.goreleaser.yaml`.
- `internal/cli/cmd_launch.go`, `cmd_launch_setup_check.go`, `cmd_launch_reask.go` - flow, trial login, re-ask.
- `internal/cli/prompt.go`, `terminal.go`, `terminal_pause*.go`, `output_progress.go` - questions, terminal detection, final pause, check lines.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-1, A-1, A-2, `docs/ASKED/credential-reask.md`, `docs/ASKED/no-os-service.md`
- **Open tasks:** "OS verification" in `docs/TODO.md`
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
