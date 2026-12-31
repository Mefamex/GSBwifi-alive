# NOTES - Engineering Memory and Technical Constraints

> **Core Philosophy:**  
> Code explains **"how"**; git history explains **"when"**; `NOTES.md` explains **"why"** it was built that way and **"which alternatives were tried and rejected"**.  
> Instead of burying paragraphs inside code comments, pin invisible system limits and hard-won lessons to disk here.

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## Purpose and Scope

1. **Document Invisible Constraints:** Hardware ceilings, API quotas, protocol traps, and platform quirks that cannot be inferred by reading code alone.
2. **Record Dead Ends:** Stop future sessions (human or AI) from wasting hours retrying an approach that was already tested and failed.
3. **Preserve Rationale:** Record the trade-offs accepted when making key architectural choices.

### Boundary Between `docs/ASKED/`, `docs/NOTES.md`, `docs/NOTES.local.md`, and `docs/features/`

- **Developer decided** (answered question or approved "My Own Decision"): belongs in `docs/ASKED/<topic>.md`, not duplicated here.
- **System taught us** (measured limit, rejected approach, platform quirk): belongs here.
- **Must stay private** (people/client names, internal addresses, machine-specific paths, confidential context): belongs in gitignored `docs/NOTES.local.md`. If a general lesson emerges, strip private details and move the lesson here.
- **Single-feature scope** (when using `docs/features/`): feature-specific behavior, settings, limits, and traps live in `docs/features/<feature>.md`; keep only cross-cutting architecture/platform notes here.
- Link across files instead of duplicating content; duplicates drift apart.

---

## Update Triggers

Update this file whenever:
1. **An alternative is rejected** after testing (add immediately under "Discarded Approaches" with reason).
2. **An undocumented bug/quirk is worked around** (OS, library, or network gotcha).
3. **A critical threshold is measured** (rate limit, VRAM ceiling, timeout, concurrency limit).
4. **A core architectural trade-off is settled.**

---

## AI Agent Protocol

- **Read Before Touching:** Always read this file before major refactors, proposing new dependencies, or performance rewrites. Never re-suggest an approach listed under "Discarded Approaches".
- **Pin Learned Constraints:** When the user teaches you a project/system rule or hardware limit, write it here immediately instead of leaving it in chat history.
- **Never Erase History:** Do not delete old decisions; append `Revision: Now using Y instead of X because...` underneath.
- **Prevent Bloat (Archive Rule):** Once this file exceeds **~250-300 lines**, move obsolete entries (revised or belonging to removed components) to `docs/archive/notes/YYYY.md`. Keep active `NOTES.md` focused on still-valid constraints and dead ends. Agents never read `docs/archive/` on startup (`grep` only when needed).

---

## 1. Architecture Decisions and Trade-offs

- `cmd/gsbwifi-alive` stays a thin `main`. Reusable/testable CLI logic lives in `internal/cli`; core packages are `internal/config`, `internal/daemon`, `internal/fsutil`, `internal/logx`, `internal/netinfo`, `internal/open`, `internal/plugin`, `internal/portal`, `internal/selftest`, `internal/supervisor`, `internal/update`.
- CLI JSON schemas and legacy aliases are contractual; refactors must keep `status --json`, `paths --json`, `check`, `logs`, `run`, `once`, `logout`, legacy `--daemon/-d`, `--once/-o`, `--status/-s`, `--logout/-l`, `--config/-c`, `--version/-V`, `main.version` ldflag, `plugin.yaml`, and canonical lowercase states intact.
- `settings` is an alias-style user-friendly command layered over `config`; it does not change stored `.env` / `config.yaml` formats. `.env` only loads from `config_dir` (or `--config` directory + sibling `.env`, never CWD). Secrets belong in `.env`, `GSBWIFI_TC_KIMLIK`, or `GSBWIFI_SIFRE`, never `config.yaml`, logs, commits, examples, or output.
- Build-time version remains injectable with `-X main.version=...`; `cmd` receives `version` and passes it into `internal/cli.Main`.
- User-facing text is Turkish, always. Log keys, JSON field names, and error codes (`invalid_credentials` etc.) stay English so machine contracts and log analysis remain stable. Every configuration error ends with the command that fixes it (for example `gsbwifi-alive settings set`).
- Product rule: no OS service and no autostart; the process is visible only while its terminal window is open. No user-facing text may point at service documentation. `run` is described as foreground, and the legacy `--daemon/-d` flag only aliases `run` (its help must not promise background execution). Launchers fail with a Turkish, OS-specific fix message when the binary is missing or not executable.

---

## 2. Discarded Approaches (Dead Ends)

- **Re-exec into arbitrary Linux/macOS terminal emulators from `run()`:** removed because no reliable cross-platform detection exists and it broke piped/non-interactive use; ship explicit `.desktop`, `.command`, `.cmd` launchers instead.
- **Remove destination + rename for atomic replacement:** rejected; it breaks atomicity. Use `os.Rename` on POSIX and `MoveFileExW(MOVEFILE_REPLACE_EXISTING|MOVEFILE_WRITE_THROUGH)` on Windows.
- **Put all settings in `config.yaml`:** rejected; secrets remain in `config_dir/.env`, other knobs in `config.yaml`, `GSBWIFI_*` overrides win.
- **CAPTCHA automation:** rejected; detect `captcha_required`, back off, never solve/forward CAPTCHA or OTP.
- **OS service / autostart (2026-12-09, Mefamex):** rejected for good. The app works only while it is open; no systemd/launchd/Task Scheduler units, no restart service. Double click = foreground `run`.
- **Removing the no-args + non-TTY guard so every no-args start runs:** rejected; it mixes up raw-binary GUI starts, pipes and CI. Launchers open a terminal, so no arguments there already means setup + `run`; they keep calling the binary without `run` (`docs/ASK.md` A-1).
- **PID file as the single-run lock:** replaced on 2026-12-09 (#5); a reused PID after a crash or power loss blocked `run`. The OS lock (`flock` / `LockFileEx` on offset `0x7FFFFFF0`) is the only truth; the PID inside `run.lock` is informational.
- **Deleting `run.lock` in `Release`:** rejected; after unlock + close, a process that already opened the old inode and one that creates a new file can both hold "the" lock. The file is truncated and kept.
- **`golang.org/x/term@latest`:** not bumped on 2026-12-09; it requires Go 1.26. Only `x/sys` was raised (v0.44.0, needs Go 1.25). Revision 2026-12-19: Go 1.25 is no longer supported upstream, so the minimum is Go 1.26 and `x/term` / `x/sys` are current.
- **`go.yaml.in/yaml/v4` (2026-12-19):** not used. `gopkg.in/yaml.v3` is archived; its maintained continuation `go.yaml.in/yaml/v3` is a drop-in replacement that gets security fixes, and this project needs none of the v4 features.

---

## 3. Verified Constraints and Thresholds

- `CGO_ENABLED=0`; no C/CGO dependencies; targets: `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`.
- Check interval minimum `5` seconds; default `60`; timeouts: connectivity probe 10 s, portal requests 20 s, post-login verification 3 x 4 s; log rotation `5 MB × 5`; `.env` / `config.yaml` `0600` recommended + applied by `settings`, `.env` created by `settings set`, `config_dir` `0700`, POSIX permission warnings; Windows uses ACL guidance.
- Login requires HTTPS, TLS verification always on, only configured portal host receives credentials, no redirects, no proxy, no portal response bodies, no secrets/TC/cookie/auth/token logging; CAPTCHA never solved.
- `check_interval`, `log_level`, `target_ssid`, `update_check`, `auto_update`, `portal.login_url`, `portal.logout_url`, `portal.test_url`, `portal.test_urls` (`GSBWIFI_TEST_URLS`), `portal.username_field`, `portal.password_field`, `portal.success_text`, `GSBWIFI_LOG_LEVEL`, `GSBWIFI_CONFIG`.
- Canonical repo `Mefamex/GSBwifi-alive`, project name `GSBwifi-alive`, binary `gsbwifi-alive`, module `github.com/Mefamex/GSBwifi-alive`, repo topic `mefamex`.

---

## 4. Platform Quirks and Gotchas

- Windows console double-click closes when process exits; no-args + `launchedFromExplorer()` pauses before `os.Exit`. `.cmd` launcher also uses `pause`; don't double-pause raw exe + `.cmd` unless both are used.
- Windows `os.Rename` cannot replace existing destination; `renameReplace` handles replace. `os.Chmod(0600)` is not full ACL hardening; `icacls /inheritance:r /grant:r "%USERNAME%:R,W"` documented.
- Windows SmartScreen and macOS Gatekeeper can block unsigned binaries; `.command` needs executable permission; `.desktop` needs executable permission + desktop trust; Linux raw binaries opened from file manager may not get a terminal, use shipped launcher.
- macOS state/config paths, Linux XDG paths, Windows `%APPDATA%` / `%LOCALAPPDATA%`; no Unix-only shared code; `SIGTERM` and `SIGHUP` are used only for graceful shutdown (`internal/cli/shutdown_signals.go`; an ignored `SIGHUP`, as under `nohup`, stays ignored) and cross-compile.
- Real live GSBWIFI smoke, NerveDispatch, wifiSentinel, and desktop GUI checks require external systems/credentials; not inferred as tested.
- **Linux `nmcli dev wifi` active scan:** calling `nmcli -t -f active,ssid dev wifi` without `--rescan no` triggered a 3-4 s active Wi-Fi scan on every keep-alive cycle (observed in live logs on 2026-12-11/12). Always pass `list --rescan no` (~10 ms).
- **Post-login NAT/firewall settling:** GSBWIFI can accept a login POST in ~150 ms while outbound HTTP takes 1-2 s to open; a single 10 s verification probe stalled and caused false `login_failed` + 2 min backoff in live logs. `daemon.verify()` retries up to 3 times with a 4 s per-attempt timeout and 1 s delay. Revision 2026-12-16: the stall was not settling time but a reused connection opened before the login (see section 6); `Portal.Login` now closes it and the first attempt succeeds. The retries stay as a safety net.
- **Turkish locale and `[a-z]`:** with `LANG=tr_TR.UTF-8`, `grep`/`awk` ranges like `[a-z]` do not match `i`. Scripts and Makefile recipes that use character ranges must set `LC_ALL=C` (seen in `make help` on 2026-12-11).

---

## 5. Diagnostic logging

- `internal/daemon.Cycle` uses `cycle-N` `cycle_id`, explicit `phase`, safe `error_code`, safe `reason`, `http_status`, `duration_ms`, `check_status`, `verify_status`, `portal_host`, `location_host`, `current_ssid`, `target_ssid`, `on_target_network`; never log raw `portal.Error.Err`, response bodies, form data, cookies, T.C. Kimlik No, or `GSBWIFI_SIFRE`. `Run` logs `delay_ms`, `backoff_multiplier`, `failures`, `next_check_at`. Since v0.1.7 a healthy cycle writes one INFO line and the rest at DEBUG. Full field list: `docs/features/logging.md`.
- **Stopping is not a failure (2026-12-19).** Ctrl+C during a probe cancels its request, which looked like `network_error`: the last state became `disconnected` and the day got a false outage. `cycle.finish` drops such a cycle (`discardCycle`).
- **Reports people send must be private by default (2026-12-19).** `logs inspect --json` carried raw `current_ssid` values while the docs asked users to send it. Anything the docs ask users to share goes through `Redactor`.
- `internal/portal.ReasonOf` returns fixed reason labels only (DNS, connection refused/reset/unreachable, timeout, TLS, HTTP 4xx/5xx, invalid credentials, CAPTCHA/OTP, cross-host redirect, invalid redirect, etc.); raw error strings are inspected locally but never returned as log detail. `HTTPStatusOf` extracts numeric status only. `CodeOf` remains canonical `last_error`.
- `logx.AnalyzeFile` reads a supplied log or `gsbwifi-alive.log` + rotated siblings; `logx.Analyze` is tolerant of non-slog lines; `logx.Sanitize` scrubs checksum-valid T.C. Kimlik No + obvious `password/sifre/secret/token/authorization/cookie/jsessionid/sessionid/api_key/private_key` key-value forms + `GSBWIFI_SIFRE` + `GSBWIFI_TC_KIMLIK`. `logx.RenderAnalysis` + `cmdLogsInspect` expose human + JSON + filters; `logs --export` remains stricter sanitized support bundle path.
- `docs/features/logging.md` is the canonical diagnostic guide. If a friend sends raw logs, inspect `logs inspect --file`; ask for `logs inspect` / `logs inspect --json` or `logs export --level strict --yes` when secrets/PII are suspected; never ask for `.env`.

---

## 6. GSBWIFI portal facts (live, 2026-12-09)

- **Two different logouts.** `GET /logout` is Spring Security web logout: 302 to `/cikisSon.html?logout=1`, the page says "Logout Successful", but the **internet session stays**. The portal button "Oturumu Sonlandır" / "End Session" ends the internet session: a PrimeFaces AJAX POST of form `servisUpdateForm` to `/index.html` with source `servisUpdateForm:j_idt127`, `javax.faces.partial.ajax=true`, `javax.faces.partial.execute=@all` (PrimeFaces 6 default when no `process`), the page's `javax.faces.ViewState` and header `Faces-Request: partial/ajax`. It needs the `JSESSIONID` web session, so a cookie jar is required. Verified by clicking the button in a real browser and live on GSBWIFI Linux (`2026-12-13`).
- **`generate_204` is not trustworthy on GSBWIFI.** After End Session, `connectivitycheck.gstatic.com/generate_204` still answered 204 while arbitrary sites failed. A logout or connectivity check must also test the portal root (`/` redirects to `/login.html` when logged out) or a non-whitelisted URL. Revision 2026-12-13: `portal.test_urls` does this (one intercepted URL outweighs a 204); the default is still the single `generate_204`, because the portal usually redirects it or leaves it unanswered soon after a logout.
- **Silent network after logout (2026-12-12, live on Linux).** After a successful `logout`, `http://connectivitycheck.gstatic.com/generate_204` got no answer at all (TCP connect about 35 ms, then timeout) while `https://wifi.gsb.gov.tr/login.html` returned 200 in 0.2 s; `check --test-login` restored the internet at once. In a second run the probe still answered 204 right after the logout and went silent within about 10 s, and one portal request took 5.1 s, so the portal and reachability timeouts are now 20 s. Revision 2026-12-19: the connectivity probe itself waits 10 s, because a silent network never answers and the wait only delays the login. So a missing redirect does not mean "no portal": a timed-out probe plus a portal host that answers over HTTPS is treated as logged out (see [`docs/features/keep-alive.md`](./features/keep-alive.md)).
- **Connections opened before a login stay dead (logs of 2026-12-12 to 12-16).** All 7 logins after a redirect needed a second verification attempt (first one timed out after 4 s); both logins after a silent probe, where no connection was left to reuse, passed at once. `Portal.Login` therefore closes idle connections after success. Confirmed live on 2026-12-19: 4 of 4 redirected logins verified at the first attempt in 0.2-0.6 s; v0.1.6 needed 5.1-5.3 s in every redirected login of the logs.
- **Used-up quota (live 2026-12-19).** `/index.html` then shows `Your quota is expired.` in the remaining-quota cell. The portal still accepts logins and the connectivity probe still answers 204; HTTPS pages loaded, but took about 6 s each.
- **Quota.** The "Kota Bilgileri" tab shows two packages, `Sosyal Media` and `Toplam` (on an English portal page the labels are English, for example `Total`; code must not depend on them), each with `Paket Tipi`, `Toplam Kota (MB)`, `Toplam Kalan Kota (MB)`, `Başlangıç Tarihi`, `Sona Erme Tarihi`, `Kalan Kota Zamanı` (for example `22 gn 2 sa 54 dk 50 sn`). The portal says the data refreshes every 5 minutes. Reading it needs login, `JSESSIONID` and ViewState. Keep MB as numbers, dates and remaining time as raw strings; never output name, location, session/login time or recent activity from that page.
- **Quota page without a web login (live 2026-12-19).** While the internet session was active, `/index.html` showed the quota to a client with no `JSESSIONID` (`web_session=none` in 6 of 6 reads), also right after a login. The kept cookie only matters when the portal asks for a login.
- **Login response classes.** 401, failure redirects and rejection text (Turkish case folding in `portal/textmatch.go`) are `invalid_credentials` and stop automatic login; an unknown 200 or a 403 is `login_failed` and is retried with backoff (#3, #4).
- **Two auto-login apps fight over the portal.** The older Python implementation did not honor `run.lock`; it was removed from the developer machine on 2026-12-11 (`docs/ASK.md` D-19). Any other auto-login tool must not run beside this app.

---

## 7. Build, release and code rules (2026-12-09)

- **Names (N-2, N-5, N-6):**
  - `internal/plugin` keeps its name: it is the NerveDispatch plugin interface (status/paths contracts, quota in status, run lock), not general state; see its package comment.
  - `GSBwifi-alive` is the repository name (README H1, URLs); `gsbwifi-alive` is the binary, module path suffix and document titles.
  - `GSBWIFI_TC_KIMLIK` and `GSBWIFI_SIFRE` stay Turkish: they name Turkish identity fields users recognise, are already in released docs and user `.env` files, and are covered by `config_schema` tests; renaming would break existing setups. All other names are English.
  - Commit scopes in use: `cli`, `config`, `daemon`, `portal`, `logx`, `plugin`, `update`, `fsutil`, `netinfo`, `launcher`, `release`, `ci`, `docs`; prefer the package name.
- **Tags:** `v0.1.0` is a lightweight tag; all later tags (`v0.1.1` and newer) are annotated. Never move or rewrite a published tag; create the next one with `git tag -a vX.Y.Z -m ...` (H-3).
- **Public history hygiene (2026-12-11):** full-history scan of all refs found no personal absolute paths, phone numbers/WhatsApp IDs or real T.C. Kimlik No; `gitleaks detect --log-opts=--all` found no leaks (75 commits). Repeated 2026-12-19 over all refs, plus the text of all PRs, issues and releases: no leaks, no personal paths, phone numbers, network names other than `GSBWIFI`, or credentials; the only checksum-valid T.C. Kimlik No is a well-known public test value used in tests. Re-run before each release: `git log -p --all | grep -E '(/mnt/|/home/|/Users/)[A-Za-z0-9._-]+'` and `gitleaks detect --redact --log-opts=--all` (H-1).
- **Version:** `-X main.version=vX.Y.Z` wins; without it `debug.ReadBuildInfo` gives the module version for `go install ...@vX.Y.Z`; otherwise `dev`. Revision 2026-12-27: a plain `go build` inside the repository also gets a version from Go (a pseudo-version such as `v0.1.12-0.<time>-<commit>`), so `dev` appears only without VCS data. `make` and GoReleaser both inject a `v`-prefixed version. `plugin.yaml` `version` must equal the newest released version heading in `CHANGELOG.md` (test enforced).
- **Go:** module minimum `go 1.26.0` (required by `x/term` and `x/sys`); the test matrix runs on exactly that version, while the build, staticcheck, govulncheck and release jobs use stable Go. Revision 2026-12-19: releases up to v0.1.8 were in fact built with Go 1.25.0, because `release.yml` read the version from `go.mod`; `govulncheck -mode=binary` listed 65 standard library findings in the v0.1.8 Linux binary. `release.yml` now uses `stable` + `check-latest`. Never point it back at `go.mod`; check a release with `go version <binary>`. Stable Go (1.27) needs macOS 13 or later.
- **CI:** test matrix ubuntu/windows/macos; separate `staticcheck` and `govulncheck` jobs run `make staticcheck` / `make vuln` for `GOOS=linux|windows|darwin`. Tool versions are pinned in the `Makefile` (`STATICCHECK_VERSION`, `GOVULNCHECK_VERSION`) and installed into `.tools/`; they need Go >= 1.26, so those jobs use stable Go and locally `go` switches toolchain automatically. Dependabot (`.github/dependabot.yml`) opens weekly PRs for Actions and Go modules, not for these two pins. Tests must isolate `HOME`, `APPDATA`, `LOCALAPPDATA`, `USERPROFILE` and use `filepath`, never hard-coded `/`.
- **Release attestation:** `release.yml` runs `actions/attest@v4` (successor of `attest-build-provenance`) over `dist/*.tar.gz`, `dist/*.zip` and `dist/checksums.txt`; needs `id-token` and `attestations` write. Verify with `gh attestation verify <file> --repo Mefamex/GSBwifi-alive`. GoReleaser uploads the draft before the attest step, so a failed attest leaves a draft with unattested files: publish a draft only when the whole workflow run is green; a re-run replaces it (`release.replace_existing_draft`). Verified on v0.1.10, the first release with it (2026-12-22); older releases have none. It is not code signing and `update --apply` does not use it.
- **Release signature:** after the release run is green and before publishing the draft, run `scripts/sign-release.sh vX.Y.Z` on the maintainer computer; it signs `checksums.txt` with `~/.ssh/id_ed25519` and uploads `checksums.txt.sig`. The key never goes to GitHub or CI. A new key means a new line in `release-signers`; keep old lines so old releases stay verifiable.
- **`internal/cli` tests must not reach the real portal (2026-12-22).** Until 2026-12-22 `make test`, `make verify` and the pre-push hook could contact the real GSBWIFI portal with fake credentials, because `internal/cli/runtime.go` called `portal.New` and bypassed the `newPortalClient` seam, and some tests stubbed only `test_url`, so the default `login_url` stayed real. Build it only through `newPortalClient` (production code in `internal/cli` never calls `portal.New` directly; a test enforces this) and stay on loopback: `main_test.go` replaces the seam and the default HTTP transport with loopback-only ones (no proxy) that record every other dial and fail the whole run. A new test needing a portal uses `httptest` on `127.0.0.1`.
- **File size:** no non-test Go file over 250 lines (`cmd/gsbwifi-alive/modular_test.go`). Split by concern in the same package; a split is a pure move (compare sorted non-import lines before and after).
- **Update check:** `update` and `run` (healthy-only background notice) notify only by default; `update --apply` performs an explicit HTTPS download verified against `checksums.txt` SHA-256 (`docs/ASK.md` D-15). At most one GitHub check per 24 h, cached in the state dir; opt out with `update_check: false` / `GSBWIFI_UPDATE_CHECK=false`. Revision 2026-12-27: the 24 h limit and the opt-out apply to the background check of `run` only; `update` and `version --check` are typed by the user and always ask GitHub (`Force` in `internal/cli/cmd_update.go`, `cmd_version.go`). Revision 2026-12-31: `run` of an official build installs a release by itself after 72 h (`auto_update`), and every install needs a valid `checksums.txt.sig`; rules in [`features/update-check.md`](./features/update-check.md).
