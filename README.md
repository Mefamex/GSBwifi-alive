# GSBwifi-alive

**English** · **[Türkçe](./README.tr.md)**

|              |                                                                                 |
| ------------ | ------------------------------------------------------------------------------- |
| **Author**   | [Mefamex](https://github.com/Mefamex)                                           |
| **Website**  | [https://www.mefamex.com/](https://www.mefamex.com/)                            |
| **License**  | MIT                                                                             |
| **Created**  | 2026-12-08                                                                      |
| **Updated**  | 2026-12-31                                                                      |
| **Stack**    | Go 1.26, `go.yaml.in/yaml/v3`, `golang.org/x/term`, `CGO_ENABLED=0`             |
| **Platform** | Linux, macOS, Windows                                                           |
| **Status**   | Active Development                                                              |

GSBWIFI captive portal automatic login and keep-alive. It probes connectivity, signs in over HTTPS, verifies the session, and exposes local JSON state. One static binary serves terminal users and `wifiSentinel` / `NerveDispatch`; no runtime dependency or `sudo` is required.

> **Starting a session (developer or AI agent):** All working documents live under [`docs/`](./docs/). Read [`docs/TODO.md`](./docs/TODO.md), [`docs/NOTES.md`](./docs/NOTES.md), and [`docs/STRUCTURE.md`](./docs/STRUCTURE.md) in order. Private notes (`docs/NOTES.local.md`) are optional and never in the repository.

## 1. Architecture and Preview

```text
[connectivity probe] -> 204 ok / 302 to portal host -> [HTTPS login] -> [verify] -> state.json -> status --json -> wifiSentinel / NerveDispatch
```

Each cycle checks the configured connectivity endpoint. A matching redirect to the portal host triggers login (so does a probe that gets no answer within 10 seconds while the portal itself answers over HTTPS), a short recheck verifies it, and the result is written atomically. An optional `target_ssid` filter narrows portal handling; it is not required for detection. Disconnected checks poll every 10 seconds instead of the normal interval. Rejected credentials stop automatic login until credentials change or the process restarts. CAPTCHA and OTP are reported, never solved; after 3 CAPTCHA answers in a row automatic login stops in the same way.

**Integration.** [`plugin.yaml`](./plugin.yaml) exposes `status_cmd`, `paths_cmd`, `login-now`, `quota`, `logout`, and `export-logs` for NerveDispatch. `wifiSentinel` can run `gsbwifi-alive status --json`, for example through `WIFISENTINEL_PORTAL_HELPER_STATUS_CMD`. `login_in_progress` and `portal_login_needed` mean waiting for portal login; `captcha_required`, `login_failed`, `invalid_credentials`, and `stale` status details require attention. `invalid_credentials` prints `gsbwifi-alive settings set`.

## 2. Key Capabilities

- **Continuous keep-alive:** `run`, `stop`, `once`, `check` (`doctor`), `quota`, `logout`, `status`, `settings`, `paths`, `open`, `logs`, `version`, `update`, `self-test`, and a one-command interactive launcher.
- **Secure portal login:** HTTPS only, certificate verification, no redirects, no proxy inheritance, credentials sent only to the configured portal host.
- **Safe failure handling:** rejected credentials stop retries (a double-click window asks for them again in place); CAPTCHA backs off; errors are classified without response bodies; a single-run lock protects state.
- **Fresh status:** `status` / `status --json`, `schema_version: 1`, `state`, `last_check_at`, `last_error`, `details`, `running`, `stale`, `internet_online`, `last_login_at`, and PID checks. Old snapshots from a stopped process become `disconnected`, not stale portal failures.
- **Portal quota:** `quota` / `quota --json`; two-package output where present; `details.quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`; refresh every 15-30 minutes (random) while `run` is open. Per package: `package_type`, `total_quota_mb`, `remaining_quota_mb`, `start_date`, `end_date`, `remaining_time`.
- **Portable output:** human-readable Turkish CLI, quiet console logs, `-v` / `--verbose`, `--log-level debug`, rotated file logs, `logs inspect` (outage list, findings, advice), anonymized `logs --export`.
- **Double click:** Windows `.cmd`, macOS `.command`, Linux `.desktop`, and shell launchers ask for missing credentials, start foreground protection, print progress, and pause where needed.

- **Quota forecast and daily summary:** once `run` has at least 12 hours of data, `status`, `quota` and the `run` window show the average daily use and warn when the quota would run out before its renewal (`daily_usage_mb`, `estimated_empty_at` in JSON); a used-up quota is shown as "kota bitti". `status` also shows today and yesterday: outages, offline time, logins, quota used.

- **Automatic update:** while `run` is open and connected, it looks for a new release once a day and installs it 72 hours after it first saw it, only if the maintainer's signature, the SHA-256 and the new version's own offline `self-test` are fine. The program restarts in the same window. If the new version fails within 90 seconds, the previous one comes back and that release is not tried again. Turn it off with `auto_update: false`; `update --apply` installs at once.

## 3. Tech Stack and Requirements

- Released binaries need no Go, account, administrator rights, or extra runtime. Builds use `CGO_ENABLED=0` for Linux, macOS, and Windows on AMD64 and ARM64. macOS needs version 13 (Ventura) or later.
- Source builds require Go 1.26+. `make build` builds for this OS; `make snapshot` (GoReleaser) builds the same archives as a release. Release archives need neither.
- A terminal is required for interactive setup. Non-interactive runs need `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE`, or pre-saved credentials; passwords can also be piped with `--password-stdin`.
- Optional location permission can improve SSID reading on Windows 11 (24H2+) or macOS 14+. SSID reading is not needed for basic portal detection. Turn off the randomized MAC address for the portal Wi-Fi. Do not use `sudo`; it is never needed.
- `target_ssid` with Turkish characters may not match on Windows (`netsh` prints the OEM code page, CP857); leave it empty in that case.

## 4. Installation and Quick Start

### Windows

1. Download the Windows `.zip`, extract it, and double-click `gsbwifi-alive.cmd` (or `gsbwifi-alive.exe`). Enter your T.C. Kimlik No; the password is hidden and requested twice. Keep the window open.
2. Terminal alternative: `.\gsbwifi-alive.exe` or `.\gsbwifi-alive.exe run`.
3. Stop with Ctrl+C or close the window; an Explorer launch may pause for Enter before closing. Nothing is installed as a service or autostart entry.
4. The binaries are not code-signed, so SmartScreen can warn: choose "More info" then "Run anyway". Before you log in to GSBWIFI there is no internet, and Windows says SmartScreen can't be reached instead: choose "Run".

### macOS

1. Download the macOS `.tar.gz`, extract it, `chmod +x gsbwifi-alive`, then double-click `gsbwifi-alive.command`. Enter your T.C. Kimlik No; the password is hidden and requested twice. Keep the Terminal window open.
2. Terminal alternative: `./gsbwifi-alive` or `./gsbwifi-alive run`; stop with Ctrl+C.
3. `chmod +x gsbwifi-alive.command`; unsigned binaries may need `xattr -d com.apple.quarantine gsbwifi-alive`.
4. Keep `gsbwifi-alive.command` beside the binary; package archives already do this.

### Linux

1. Download the Linux `.tar.gz`, extract the binary and launchers, then `chmod +x gsbwifi-alive gsbwifi-alive-launcher.sh`. Double-click `gsbwifi-alive.desktop`, or run `./gsbwifi-alive-launcher.sh`. Enter your T.C. Kimlik No; the password is hidden and requested twice. Keep the terminal open.
2. Terminal alternative: `./gsbwifi-alive` or `./gsbwifi-alive run`; stop with Ctrl+C.
3. `gsbwifi-alive.desktop` uses `Exec` in its own folder; copy it elsewhere only if you edit `Exec`. Your file manager may ask to trust it.
4. `.desktop` and shell launchers pause for Enter at the end; this does not change `run` protection.

**Source build on any platform:** `git clone https://github.com/Mefamex/GSBwifi-alive.git`, `cd GSBwifi-alive`, `make build`, `make test`. Windows without `make`: `go build ./cmd/gsbwifi-alive`. Release-style local artifacts use `make snapshot` when GoReleaser is installed.

**Verify a download (releases after v0.1.9):** each archive and `checksums.txt` carries GitHub build provenance, so you can check it came from this repository's release workflow: `gh attestation verify <file> --repo Mefamex/GSBwifi-alive`. Older releases have none. This does not remove SmartScreen or Gatekeeper warnings; it is not code signing.

**Maintainer signature (from v0.1.12):** `checksums.txt.sig` is the maintainer's SSH signature of `checksums.txt`; [`release-signers`](https://github.com/Mefamex/GSBwifi-alive/blob/main/release-signers) holds the public key. With `checksums.txt`, `checksums.txt.sig` and `release-signers` in one folder, on Linux or Git Bash (macOS: `shasum -a 256` instead of `sha256sum`): `ssh-keygen -Y verify -f release-signers -I mefamex -n file -s checksums.txt.sig < checksums.txt`, then `sha256sum -c checksums.txt --ignore-missing`. In Windows PowerShell: `cmd /c "ssh-keygen -Y verify -f release-signers -I mefamex -n file -s checksums.txt.sig < checksums.txt"`, then compare `Get-FileHash <file>` with its line in `checksums.txt`. This is not Windows or macOS code signing; `update --apply` and the automatic update check this signature with the key built into the program and refuse a release without it (versions up to v0.1.14 check SHA-256 only).

## 5. Configuration

`gsbwifi-alive settings set` saves `GSBWIFI_TC_KIMLIK` and `GSBWIFI_SIFRE` in `config_dir/.env`, created with `0600`; existing unrelated lines are preserved. `settings set <key> <value>` (or `<key>=<value>`) atomically edits non-secret keys in `config.yaml` and rejects secrets. `settings` / `settings show [--json] [--defaults]` show masked values; `settings keys [--json]` lists editable keys; `settings init` creates `config.yaml`; `settings path` shows paths; `open [config|logs|state]` opens the folder in the OS file manager. `config` remains an alias. `.env` is read only from config dir, never from the working directory. `GSBWIFI_*` environment variables override `.env`, which overrides `config.yaml`, which overrides defaults.

| Platform | Config dir | State dir | Log dir |
| :--- | :--- | :--- | :--- |
| Linux | `~/.config/gsbwifi-alive` | `~/.local/state/gsbwifi-alive` | `<state>/logs` |
| macOS | `~/Library/Application Support/gsbwifi-alive` | `~/Library/Application Support/gsbwifi-alive` | `~/Library/Logs/gsbwifi-alive` |
| Windows | `%APPDATA%\gsbwifi-alive` | `%LOCALAPPDATA%\gsbwifi-alive` | `%LOCALAPPDATA%\gsbwifi-alive\logs` |

`GSBWIFI_CONFIG` or `--config` selects another `config.yaml`; `.env` is beside it. `gsbwifi-alive paths` prints real paths. `XDG_CONFIG_HOME` and `XDG_STATE_HOME` affect Linux. On Windows, pass `--harden-acl` to `settings set` (or run `icacls ... /inheritance:r /grant:r "%USERNAME%:R,W"`) to restrict `.env` to your user; the program prints a warning when secrets leave `%APPDATA%` without `--harden-acl`.

```yaml
target_ssid: ""            # empty disables SSID filter
check_interval: 60         # seconds, minimum 5
log_level: info
update_check: true         # daily check for a newer release
auto_update: true          # install it after 72 hours; no effect if update_check is false
portal:
  login_url: "https://wifi.gsb.gov.tr/j_spring_security_check"
  logout_url: "https://wifi.gsb.gov.tr/logout"
  test_url: "http://connectivitycheck.gstatic.com/generate_204"
  # Optional multi-URL connectivity check (or GSBWIFI_TEST_URLS comma-separated):
  # test_urls:
  #   - "http://connectivitycheck.gstatic.com/generate_204"
  #   - "http://detectportal.firefox.com/success.txt"
  username_field: "j_username"
  password_field: "j_password"
  success_text: "giriş başarılı"
```

Prefer interactive `settings set` or `--password-stdin`. `--password` can reach command history and `ps`; it is listed last. `--tc`, `--tc-stdin` (keeps the T.C. number out of `ps`; with `--password-stdin` it is the first line), `--password`, `--password-stdin`, `--config` are command-line forms; see `gsbwifi-alive settings set --help`. For example, `gsbwifi-alive settings set --tc <11-haneli-tc> --password-stdin` is preferred over `gsbwifi-alive settings set --tc <11-haneli-tc> --password 'sifre'`. `GSBWIFI_TARGET_SSID`, `GSBWIFI_CHECK_INTERVAL`, `GSBWIFI_LOGIN_URL`, `GSBWIFI_LOGOUT_URL`, `GSBWIFI_TEST_URL`, `GSBWIFI_TEST_URLS`, `GSBWIFI_USERNAME_FIELD`, `GSBWIFI_PASSWORD_FIELD`, `GSBWIFI_SUCCESS_TEXT`, `GSBWIFI_LOG_LEVEL`, `GSBWIFI_UPDATE_CHECK`, `GSBWIFI_AUTO_UPDATE`, `GSBWIFI_TC_KIMLIK`, and `GSBWIFI_SIFRE` are supported. Old `config.ini`, `--speed`, and `--full-cycle` are not.

## 6. Usage and Commands

```bash
gsbwifi-alive                         # interactive setup, then continuous protection
gsbwifi-alive run                     # foreground keep-alive (--replace stops existing)
gsbwifi-alive stop                    # stop a running `run` (exit 6: nothing was running)
gsbwifi-alive once                    # one check; --json for contract output
gsbwifi-alive check                   # diagnostics (alias: doctor); --test-login, --test-logout, --json
gsbwifi-alive quota                   # portal quota; --json
gsbwifi-alive update                  # check for newer release (--apply verifies and installs now)
gsbwifi-alive self-test               # offline check of the program itself; --json
gsbwifi-alive status                  # human status; --json for machine output
gsbwifi-alive paths                   # --json prints contract paths (schema_version, app, version, os, arch, lock_file)
gsbwifi-alive open logs               # open config, logs, or state dir in file manager
gsbwifi-alive settings set            # hidden password, asked twice
gsbwifi-alive settings keys           # list editable config.yaml keys (--json)
gsbwifi-alive settings set log_level=debug
gsbwifi-alive logs --tail 100         # recent logs
gsbwifi-alive logs inspect            # outages, findings and recommendations
gsbwifi-alive logs export --level strict --yes
gsbwifi-alive logout                  # end internet session (portal `End Session`, not web `/logout`)
gsbwifi-alive version --json --check
```

Global `-v`, `--verbose`; `--log-level` for `run`, `once`, `check` and `logout`; `-c`, `--config`, `--help` per command. `settings set` saves credentials; `login-now` maps to `once`; `doctor` maps to `check`. `logs export` (and `logs --export`) supports `--out`, `--level` / `--redact-level standard|strict`, `--yes`; non-interactive export requires `--yes`. Full field map: [`docs/features/logging.md`](./docs/features/logging.md).

**Exit codes.** `0` success / connected; `1` configuration, I/O, unknown command, or general error; `2` `login_failed` / `captcha_required`; `3` disconnected or `check` found no session; `6` `stop` found nothing running. `once` returns `2` for rejected credentials and CAPTCHA, `3` when not connected. `settings show` does not fail merely because credentials are missing.

**`status --json`.** `state` is `connected`, `portal_login_needed`, `login_in_progress`, `captcha_required`, `login_failed`, or `disconnected`. `last_error` is `""`, `tls_error`, `timeout`, `cross_host_redirect`, `invalid_credentials`, `login_failed`, `captcha_required`, `http_error`, or `network_error`. `details.stale`, `details.internet_online`, `details.current_ssid`, `details.target_ssid`, `details.last_login_at`, `details.pid`, `details.os`, `details.arch`, `details.on_target_network`, `details.untrusted_fields`, and the quota fields `details.quota_packages`, `details.last_quota_check_at`, `details.quota_stale`, `details.quota_error`. Stale output keeps schema fields; no fields are removed. Human stale output says to start `gsbwifi-alive run`. All fields: [`docs/features/status-contract.md`](./docs/features/status-contract.md).

**Contract for consumers.** Treat the connection as healthy only when `running` is `true`, `details.stale` is `false` and `state` is `connected`. A stopped process keeps its last `state` until the snapshot is older than three check intervals (at least 180 s); only then `details.stale` becomes `true` and `state` becomes `disconnected`. `login_in_progress` is reported from before the portal login request until that login ends; do not switch networks while it is reported. This covers `run`, `once` (the `login-now` action) and `check --test-login`, also when `once` or `check` logs in next to a running `run`; during such a login `last_error` is empty, `details.internet_online` and `details.stale` are `false` (so `check --test-login` briefly reports no internet even on a working connection), and `running`, `last_check_at` and the remaining fields still come from `run`. Afterwards the values saved by `run` return and can be old until its next check. Next to a running `run`, the login of a killed `once` or `check` is reported until the system has reaped that process, at most 5 minutes. The web login that `quota`, `logout`, `check --test-logout` and the quota refresh of `run` may send is not reported. Otherwise the state describes the check at `last_check_at`, so it can predate a network change or a suspend. The program never writes the T.C. Kimlik No or the password into this output.

**Command path.** `plugin.yaml` uses `./gsbwifi-alive`, relative to the folder of an unpacked release. A copy of the manifest kept elsewhere should call `gsbwifi-alive` from `PATH` with the same arguments.

### While it runs

The program works only while its terminal window is open. Closing the window or pressing Ctrl+C stops it; nothing is installed as a service, scheduled task, or autostart entry, and nothing keeps running in the background. Console progress appears only on a terminal, but logs always go to the log file, so after a problem run `gsbwifi-alive logs inspect` and, for support, `gsbwifi-alive logs --export --redact-level standard`. Integrations use `status --json`, `paths --json`, `login-now`, and `export-logs`; live external checks require the installed tools.

## 7. Safety and Red Lines

1. **Only HTTPS** for `login_url`; plain HTTP credentials are rejected.
2. **TLS verification always on.** `InsecureSkipVerify` is not exposed; self-signed or wrong-host certificates receive no credentials.
3. **Only portal host.** Credentials are sent only to `login_url`; cross-host redirects are rejected; no credential forwarding.
4. **No redirect following.** Same-host login redirects are inspected for failure markers; other redirects are classified, not followed.
5. **No proxy inheritance.** Environment or system proxies cannot reroute portal traffic. No CAPTCHA / OTP automation; no human verification bypass.
6. **No password leaks.** Credentials are masked in settings/log output, not printed by `logs`; `.env` uses `0600`; `--password` exposes argv/history, prefer hidden input or `--password-stdin`.
7. **KVKK-friendly logs.** T.C. Kimlik No checksum masking, sensitive attributes scrubbed, no portal bodies; `logs --export` anonymizes hostname, username, SSID/BSSID/MAC, IP, email, secrets; `--yes` confirms, `strict` gives `***`. `logs inspect` hides Wi-Fi names, user folders and addresses too. `.env`, logs, `state.json`, and `history.json` (quota reads and 31 days of totals) stay on the computer.
8. **No Wi-Fi takeover.** No adapter toggles, network priority changes, SSID switching, or failover. No secrets in repo. No `sudo`. Own errors are reported; nothing is silently hidden.

## 8. Project Structure (Root)

Start at [`docs/STRUCTURE.md`](./docs/STRUCTURE.md). Root-level:

- [`cmd/`](./cmd/) thin CLI entrypoints; [`cmd/gsbwifi-alive/`](./cmd/gsbwifi-alive/) calls `internal/cli`.
- [`internal/`](./internal/) `cli`, `config`, `daemon`, `fsutil`, `logx`, `netinfo`, `open`, `plugin`, `portal`, `selftest`, `supervisor`, `update`.
- [`launchers/`](./launchers/) Windows, macOS, Linux double-click files.
- [`scripts/`](./scripts/) release signing; [`release-signers`](./release-signers) public key of the maintainer signature.
- [`docs/`](./docs/) `TODO`, `TODO.DONE`, `NOTES`, `STRUCTURE`, `ASK` + `ASKED/`, and [`docs/features/`](./docs/features/) (`command-line`, `double-click-launch`, `keep-alive`, `single-instance`, `settings`, `status-contract`, `diagnostics`, `logging`, `quota-logout`, `usage-history`, `update-check`, `release-verification`).
- `dist/` generated artifacts, not tracked; [`config.example.yaml`](./config.example.yaml); [`.env.example`](./.env.example).
- [`plugin.yaml`](./plugin.yaml); [`Makefile`](./Makefile); [`CHANGELOG.md`](./CHANGELOG.md); [`LICENSE`](./LICENSE); [`docs/archive/plan-2026-12-08.md`](./docs/archive/plan-2026-12-08.md).
- [`README.md`](./README.md); [`README.tr.md`](./README.tr.md); [`.gitignore`](./.gitignore); [`.gitattributes`](./.gitattributes); [`.githooks/`](./.githooks/); [`.github/`](./.github/); [`.goreleaser.yaml`](./.goreleaser.yaml).
- [`go.mod`](./go.mod); [`go.sum`](./go.sum); root `.gitignore` rules; generated binary output is not committed.

## 9. License

MIT; see [`LICENSE`](./LICENSE).
