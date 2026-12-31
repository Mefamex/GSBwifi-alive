# Single instance

> **What It Does:** Makes sure only one `run` works at a time, and lets a new one take over cleanly with `run --replace`; `stop` ends it.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-27, commit `0aea0a4`  
> **Verification command:** `go test -race -count=1 -run 'Lock|Replace|Stop|Login' ./internal/plugin/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- The OS file lock on `run.lock` is the only truth; never decide by the PID inside the file.
- Never delete `run.lock` on release: two processes could then hold "the" lock (`docs/NOTES.md` section 2).
- Never kill the other process; `--replace` only asks it to stop and gives up if it does not.
- `once` and `check` never write the `state.json` of a running `run`.
- Do not probe the lock without need: the probe takes a free lock for a moment, and a `run` starting then would fail.

---

## 2. How It Works

1. `run` takes an exclusive lock on `run.lock` in the state folder (`flock`, `LockFileEx` on Windows). The system releases it when the process ends, also after a crash.
2. If the lock is held, a plain `run` prints the PID and the `run --replace` hint and exits with 1.
3. The holder writes `run.lock.meta` (random instance ID, PID, start time) and looks every 200 ms for `run.lock.stop`.
4. `run --replace` serializes itself with `run.lock.replace`, reads the meta file, writes a stop request for exactly that instance, and waits up to 15 s for the lock. The old instance finishes like after Ctrl+C.
5. Without a readable meta file, or after the 15 s, it fails; the old instance is usually still running, but one that already read the stop request can still stop later.
6. `stop` uses the same request as `run --replace`, then releases the lock at once. It reads no configuration. Exit 0 stopped, 6 nothing running, 1 it could not stop it or could not read the lock file. The first-time credential setup runs before the lock is taken, so `stop` answers 6 there; a double-click window that is asking again after a rejection ends normally.
7. When an update restarts the program, `run.lock.restart` (valid 15 s) marks the moment in which nobody holds the lock; `stop` waits for the new version and stops that. The new version waits up to 5 s for the lock and never asks another `run` to stop ([`update-check`](./update-check.md)).
8. `once` next to a `run` keeps the status file: it checks the lock at its start, and again before each write, because a `run` may have started meanwhile. The second check needs a live PID of another process in `state.json` and a held lock.

---

## 3. Settings and Environment Variables

None. The files live in `state_dir`; `gsbwifi-alive paths --json` shows `lock_file`.

---

## 4. Limits and Gotchas

- A leftover `run.lock` is normal and harmless.
- The lock is per state folder, so per user; `--config` does not change the state folder.
- Other auto-login tools ignore this lock; do not run one beside this app.

---

## 5. How to Test

Verification command above. Manual: open `gsbwifi-alive run` in one terminal, `gsbwifi-alive run --replace` in another.

---

## 6. Related Files

- `internal/plugin/lock.go`, `flock_unix.go`, `flock_windows.go`, `flock_other.go` - lock.
- `internal/plugin/restart.go` - restart mark.
- `internal/plugin/replace.go`, `replace_acquire.go` - meta file, stop request, takeover.
- `internal/cli/cmd_run.go`, `cmd_run_loop.go`, `cmd_stop.go`, `cmd_status.go` - use in `run` and `once`.
- `internal/daemon/state.go` - `ownedByAnotherRun`, the check before each write.

---

## 7. Links

- **Decisions:** None
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
