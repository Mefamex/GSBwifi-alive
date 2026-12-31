# Update check and automatic update

> **What It Does:** Finds newer GitHub releases; `run` installs them by itself after 72 hours, `update --apply` at once, both only with a valid maintainer signature.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31 on Linux (tests and a scripted terminal; Windows and macOS only compiled)  
> **Verification command:** `go test -race -count=1 ./internal/update/ ./internal/supervisor/ ./internal/selftest/ ./internal/plugin/ ./internal/cli/` -> `ok`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never install anything whose `checksums.txt` is not signed by a key in `trustedSigners` (`internal/update/sshsig.go`). There is no flag or setting to skip it.
- Only official release builds (`update.official=true`, set by `.goreleaser.yaml`) replace themselves without being asked. No setting or environment variable shortens the 72 hours or the 90 seconds; only the build tag `gsbwifi_testupdate` does, and releases never use it.
- Never a service, a detached process or more than one supervisor: the new version runs as a child in the same terminal and ends with it.
- `gsbwifi-alive <tag>` as the first line of `version`, the `self-test` flags `--json`, `--settings`, `--config`, and `ok` in its JSON are used by older versions. Never change them.
- The background check asks GitHub at most once per 24 h (a failed check counts too; one more when the wait ends) and only while the connection is healthy. `update` and `version --check` are typed by the user, always ask GitHub, and report an error with exit code 1.
- Remove the rollback record only after the new version had a healthy connection. No connection, typing errors and settings that the old version also finds invalid are never a reason to go back.
- Change `update-pending.json` only while holding `update.lock`.
- The exit codes 75 (restart), 76 (another run) and 77 (invalid settings) stay between `run` and its supervisor; `supervisor.PublicCode` translates them.
- Tests never reach the real network.

---

## 2. How It Works

**Check.** `run` looks 2 minutes after its start, then every 10 minutes at a local file that says whether the daily check is due. The settings are read again before each check, before the program is replaced and before the restart, so a change counts without restarting `run`; while they are invalid nothing is checked, installed or restarted. Versions are compared as semver; `git describe` suffixes count as at or ahead of their base tag; pre-releases are never offered.

**Wait.** The first sight of a release is stored with the SHA-256 of its `checksums.txt` in `update-soak.json`, using GitHub's `Date` header, so a wrong local clock does not matter. A newer release, or a changed `checksums.txt`, starts a new 72 hours. A deleted release is not installed.

**Install** (automatic and `--apply`):

1. `checksums.txt.sig` is verified: SSH signature, ed25519, namespace `file`, key built into the program.
2. The archive must match its SHA-256 in `checksums.txt`.
3. The new program is written beside the old one and run: first line of `version`, then `self-test --json`, with `--settings` if the settings are valid for the running version: the new one must accept them too.
4. The old program becomes `<program>.old-X.Y.Z`; the new one takes its place. `update-pending.json` remembers how to go back.

**Restart** (automatic only). `run` finishes as after Ctrl+C and becomes the supervisor: it starts the new version with the same arguments in the same terminal, and passes signals and the exit code on. For the next update the child exits with the internal code 75 and the supervisor starts the newer one, so there are never more than two processes.

**Way back.** If the new version ends with an error within 90 seconds, the supervisor restores the old program, writes the release to `failed-updates.json` and starts the old version. That release is never installed again, also not by `--apply`. If the program was started normally after an update (for example after `--apply`), two early failures in a row have the same effect at the next start. An error after the 90 seconds is not blamed on the update. If the new version exits with 77 (invalid settings), the supervisor checks the settings itself and goes back when they are valid. The update is final once the new version has run for 90 seconds and has a healthy connection. The `.old-X.Y.Z` file stays until the next update is final.

---

## 3. Settings and Environment Variables

- `update_check` / `GSBWIFI_UPDATE_CHECK` (default true): the background check.
- `auto_update` / `GSBWIFI_AUTO_UPDATE` (default true): install by itself. No effect while `update_check` is false. When it is off, `run` prints one notice per release.
- `GSBWIFI_UPDATE_URL`: other release address, for tests; ignored by official builds.

---

## 4. Limits and Gotchas

- **Unsigned releases cannot be installed.** Sign the draft before publishing it ([`release-verification`](./release-verification.md)).
- **Key change:** installed programs trust only the keys they were built with. Publish one release signed with the old key that contains both keys before signing with a new one. Without the old key, users must download by hand.
- Versions up to v0.1.14 have no automatic update: they need one manual update.
- Only the program file is replaced; `plugin.yaml`, launchers and READMEs beside it stay old.
- No automatic update for `dev`, snapshot and `go install` builds, in folders that cannot be written, and in folders of package managers (`/usr/bin`, Homebrew, Scoop, `Program Files`). `--apply` refuses only `dev` builds and folders it cannot write.
- `--apply` leaves an open `run` on the old version until `run --replace`.
- Each trial start of a new program may take 90 seconds: Windows Defender holds the first start of a new exe for 11-12 seconds.
- On Windows a `.old-X.Y.Z` file that is still in use is removed at a later start.
- **A broken portal login is not noticed:** the 90 seconds prove a working connection, not a login, because the portal session is often still open. Going back is then manual (next item).
- **By hand:** switch the automatic update off (`gsbwifi-alive settings set auto_update false`, otherwise the same release is installed again), close the program and rename `<program>.old-X.Y.Z` over the program. To let a failed release be tried again, delete `failed-updates.json` in `state_dir`.

---

## 5. How to Test

The verification command above builds real programs and updates them over loopback: two updates in a row, a crashing version, a killed supervisor, settings changed or broken while running, `--apply` beside an open `run`. `-short` skips that part. Manual: `gsbwifi-alive update`, `gsbwifi-alive self-test`.

---

## 6. Related Files

- `internal/update/check.go`, `semver.go` - query and comparison; `release.go`, `sshsig.go`, `download.go`, `archive.go` - verified download; `auto.go` - wait; `apply.go`, `candidate.go`, `swap.go` - install; `pending.go` - way back; `official.go` - build flag; `testhooks.go` - test build only.
- `internal/supervisor/`, `internal/selftest/`, `internal/plugin/restart.go`.
- `internal/cli/cmd_update.go`, `cmd_update_auto.go`, `cmd_selftest.go`, `cmd_version.go`.

---

## 7. Links

- **Decisions:** `docs/ASK.md` D-15, [`docs/ASKED/auto-update.md`](../ASKED/auto-update.md)
- **Open tasks:** live test on Windows and macOS (`docs/TODO.md` section 3)
- **History:** `docs/archive/todo.done/2026-12.md` (2026-12-09), `docs/TODO.DONE.md` (2026-12-31)
