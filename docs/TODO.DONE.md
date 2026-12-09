# TODO.DONE — gsbwifi-alive

> Latest first. Verification lines are repeatable commands + short results; no raw logs or secrets.

---

### 2026-12-09 (evening) - Feedback backlog, issues #1-#6, update check, file splits
- **Changes (all on `main`, CI green on linux/windows/macos):**
  - `9d1d438` CI tests portable on Windows/macOS.
  - `089fa3a` (#1), `267c365` (#2) community PRs squash-merged with Mefamex's approval.
  - `0c2e462` x/sys v0.44.0, Go 1.25 minimum, govulncheck job (#6); `4e2fb0f` govulncheck on stable Go.
  - `883bfef` run.lock as OS file lock (#5); `11923e2` keep run.lock on release (inode race reported in #5).
  - `90f98e0` `login_failed` code + captive 200 classification (#3, #4).
  - `ab33675` G-4 credentials as `logx.Secret`; `ad006fa` M-5 single `.env` parser.
  - `a7404de` `update` command + background release notice.
  - `c21c031` M-6, `ac84f93` M-7, `3ce151d` M-8, `1322d96` M-9 pure-move splits.
  - `eb7c0db` M-10 (partial) dead code + P-4 staticcheck in CI; `25a86b6` X-6 (partial) version source; `bfe1a40` M-12 250-line guard test.
- **Root Cause / Problem:** remaining Orta/Düşük items of the 2026-12-09 feedback report; issues #3-#6 opened by a contributor (the reporter verified #5 on Windows 11 with real processes and #6 with govulncheck on `main`).
- **Verification:** per commit `gofmt -l .` (empty), `go vet ./...` with `GOOS=linux|windows|darwin`, `go test -race -count=1 ./...`, `staticcheck ./...` (3 OS); splits additionally checked as pure moves by comparing sorted non-import lines of old vs new files (identical).
- **Not done:** live GSBWIFI test, quota/End Session commit (see `docs/TODO.md` Active Sprint).

### 2026-12-09 (evening, uncommitted) - Live portal findings, quota and End Session
- **Changes:** none committed. In the main checkout: `portal.EndSession`, `portal.Quota`, `quota` command, persistent quota in status (5-minute refresh while `run` is open).
- **Findings (live, with Mefamex's credentials entered by Mefamex in the terminal):** `/logout` only ends the web session; the internet session ends only with the portal's End Session button; quota lives in the "Kota Bilgileri" tab. Details in `docs/NOTES.md`.
- **Verification:** local `httptest` only; live test postponed to a session with Mefamex.

### 2026-12-09 — Diagnostic logging expansion + `logs inspect`
- **Changes:** `internal/daemon`, `internal/cli`, `internal/logx`, `internal/portal`, `docs/LOGGING`, tests; cycle phase/duration/error/reason correlation; run/once/check/logout lifecycle; `logs inspect`; safe scrub; recommendations; rotated logs; JSON/filtering.
- **Root Cause / Problem:** Friend/support logs needed precise problem localization and safe diagnosis.
- **Verification:** `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`, `gofmt`; `logs inspect` human/JSON/filter/secret tests.

### 2026-12-09 02:31 +03:00 — Modular CLI + launchers + conventions + verification
- **Changes:** Split `cmd/gsbwifi-alive` into thin `main.go` + `internal/cli` command/config/dotenv/logging/pause/usage packages; added modularization test; added structured-log sensitive-key redaction; added `renameReplace` atomic replacement incl. Windows `MoveFileExW`; atomic `config.yaml`; expanded `settings`/`config` scenarios + `settings set` aliases + log-level validation; added `launchers/` Windows `.cmd`, macOS `.command`, Linux `.desktop` + shell; added `scripts/build.sh`, `make dist`; added `.gitattributes`, `CHANGELOG`, `docs/`.
- **Root Cause / Problem:** `cmd/gsbwifi-alive/main.go` had grown into a monolith; configuration UX and double-click launcher needs across platforms; repo hygiene/release checklist.
- **Verification:** `go test ./... -count=1`, `go test -race ./...`, `go vet ./...`, `gofmt`, `CGO_ENABLED=0` 5-target cross-builds, `VERSION=0.1.1 sh scripts/build.sh`, `sha256sum -c checksums.txt`, launcher syntax checks, `.githooks/pre-commit`, `gh` publish checks. *(Final results recorded in release report; live GSBWIFI + external integrations not available.)*
