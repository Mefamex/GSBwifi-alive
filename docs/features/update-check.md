# Update check

> **What It Does:** Checks for newer GitHub releases (`update` notifies only; `update --apply` downloads and installs with SHA-256 verification).  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-27, commit `0aea0a4`  
> **Verification command:** `go test -race -count=1 ./internal/update/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never self-update without explicit `--apply` and SHA-256 verification against `checksums.txt` from the same HTTPS release.
- The background check of `run` sends at most one GitHub request per 24 h (a failed one counts too) and stays silent on network errors and captive-portal pages. `update` and `version --check` are typed by the user, always ask GitHub, and report an error with exit code 1.
- No background notice for `dev` builds.

---

## 2. How It Works

`gsbwifi-alive update` (`--json`) and `gsbwifi-alive version --check` (`--json`) compare the running version with the latest GitHub release (semver). Post-release `git describe` suffixes (`-N-gHASH`, `-dirty`) are recognized as at or ahead of the base tag, not pre-releases behind it. While `run` is open it checks 2 min after start, then every 6 h (only while `StateConnected`), and prints one notice per `run`, then stops checking. `gsbwifi-alive update --apply` downloads the matching OS/arch archive and `checksums.txt` over HTTPS (enforcing HTTPS on redirects), verifies the SHA-256 digest, and atomically replaces the executable.

---

## 3. Settings and Environment Variables

`update_check` / `GSBWIFI_UPDATE_CHECK` (default true); it switches off only the background check. Hidden `GSBWIFI_UPDATE_URL` for tests.

---

## 4. Limits and Gotchas

Version comes from `-ldflags`, else `debug.ReadBuildInfo`, else `dev` (`docs/NOTES.md`). `update --apply` refuses a `dev` build; pre-release tags are never offered. A running `run` keeps the old version until it is restarted (`run --replace`). The folder of the executable must be writable. `--apply` checks the SHA-256 only, not the attestation or the maintainer signature ([`release-verification`](./release-verification.md)).

---

## 5. How to Test

`go test -count=1 ./internal/update/ ./internal/cli/`; manual: `gsbwifi-alive update`.

---

## 6. Related Files

`internal/update/check.go`, `apply.go`, `archive.go`, `download.go`, `semver.go`; `internal/cli/cmd_update.go`, `cmd_update_notify.go`, `cmd_version.go`.

---

## 7. Links

- **Decisions:** `docs/ASK.md` D-15
- **Open tasks:** None
- **History:** `docs/archive/todo.done/2026-12.md` (2026-12-09)
