# Update check

> **What It Does:** Tells the user when a newer GitHub release exists; it never downloads or replaces anything.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-12, commit `5254e6f`  
> **Verification command:** `go test -count=1 ./internal/update/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never self-update or download a binary.
- At most one GitHub request per 24 h; silent on network errors and captive-portal pages.
- No background notice for `dev` builds.

---

## 2. How It Works

`gsbwifi-alive update` (`--json`) and `gsbwifi-alive version --check` (`--json`) compare the running version with the latest GitHub release (semver). Post-release `git describe` suffixes (`-N-gHASH`, `-dirty`) are recognized as at or ahead of the base tag, not pre-releases behind it. While `run` is open it checks 2 min after start, then every 6 h, and prints one notice per new version. The result is cached in the state dir.

---

## 3. Settings and Environment Variables

`update_check` / `GSBWIFI_UPDATE_CHECK` (default true). Hidden `GSBWIFI_UPDATE_URL` for tests.

---

## 4. Limits and Gotchas

Version comes from `-ldflags`, else `debug.ReadBuildInfo`, else `dev` (`docs/NOTES.md`).

---

## 5. How to Test

`go test -count=1 ./internal/update/ ./internal/cli/`; manual: `gsbwifi-alive update`.

---

## 6. Related Files

`internal/update/check.go`, `semver.go`; `internal/cli/cmd_update.go`, `cmd_update_notify.go`, `cmd_version.go`.

---

## 7. Links

- **Decisions:** `docs/ASK.md` D-15
- **Open tasks:** None
- **History:** `docs/TODO.DONE.md` (2026-12-09)
