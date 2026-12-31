# ASK - Open Questions and Decision Queue

> **Core Principle:** *"Never code on an unverified assumption."*

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Open Questions

| No | Question | Options / Proposal | Blocking? |
| :--- | :--- | :--- | :--- |
| Q-1 | (closed 2026-12-31: B, signature removed) Every install (automatic and `--apply`) requires the maintainer signature `checksums.txt.sig`; an unsigned release cannot be installed. Keep it? | A: keep (recommended, implemented) / B: SHA-256 only, as in wifiSentinel | Closed |

---

## 2. My Own Decision (Autonomous Choices)

Mefamex kararları (2026-12-09): V-1 ... V-10 önerildiği gibi onaylandı. The detailed choices and rationale are in the feedback report; approved project decisions are recorded here.

| No | Parameter / Area | Chosen Decision | Rationale / Why This Path? |
| :--- | :--- | :--- | :--- |
| V-1 | Double-click behavior | Missing credentials ask for setup, then foreground continuous protection (`run`); one human-readable line per cycle; no menu. Ctrl+C or close the window stops. | Keep the session alive; avoid a one-check false impression. |
| V-2 | README language | [`README.md`](../README.md) English + [`README.tr.md`](../README.tr.md) Turkish; same nine sections; language switch links. | Template rule; public repo; Turkish quick start. |
| V-3 | Rejected password | On `invalid_credentials`, stop automatic login; remain `login_failed`; check connectivity; retry when `.env` mtime, `GSBWIFI_TC_KIMLIK`, `GSBWIFI_SIFRE`, or restart changes credentials. Revision 2026-12-22 (agent; approved by Mefamex on 2026-12-23, together with a notice about it in `status`, `check`, `quota` and once a day in the `run` window): the quota refresh follows the same rule; a rejection seen only there stops quota logins, not the captive-portal login; a configuration that cannot be loaded does not count as a change. | Prevent account lockout and infinite retry loops. |
| V-4 | `config` vs `settings` | `settings` is official; `config` hidden alias. Visible `settings set` flags: `--tc`, `--password`, `--password-stdin`; `--password` listed last. Hidden `--tc-kimlik`, `--kimlik`, `--sifre` remain for one version. Revision 2026-12-12: the hidden flags were removed in v0.1.4. Revision 2026-12-27: `--tc-stdin` added. | Reduce surface without breaking callers. |
| V-5 | Task runner | `Makefile`; no `justfile`. Windows source build uses `go build`. | Keep development tooling simple. |
| V-6 | `plan.md` | Move to `docs/archive/plan-2026-12-08.md`, not delete; update links. | Keep root small; preserve history. |
| V-7 | Release path | Single GoReleaser path; add launchers; `scripts/build.sh` removed (`make snapshot` replaces it). Tag-triggered draft release workflow; no tag pushed by this work. | One reproducible package; orchestrator handles release. |
| V-8 | Stale status | If process is not live and `last_check_at` is empty or older than `max(3 * check_interval, 180s)`, report `disconnected`, clear `last_error`, `internet_online=false`, `stale=true`. | Avoid stale portal decisions in wifiSentinel. |
| V-9 | Console verbosity | Human summary + `warn`/`error` on console; full logs in file. `-v` / `--verbose`, or `--log-level debug`, mirrors file logs to console. | Readability; file logs remain available. |
| V-10 | `logs inspect` | Keep and simplify; recommendations table; no removal. | Support diagnosis; removal would be risky. |
| A-1 | Launchers and `run` (was Q-1, decided by the agent 2026-12-11 under Mefamex's night rule "decide non-critical questions yourself") | Launchers keep calling the binary with no arguments; no `run` added. | No arguments already means V-1: ask for missing credentials, then foreground `run`. Passing `run` would skip that first-time setup and fail instead. Easy to revisit. |
| A-2 | Service text in docs and first-run banner (was Q-1b) | Removed the "Service" section from both READMEs and the startup hint; replaced with "works only while the window is open". `usage` says `run` is foreground, legacy `--daemon/-d` help no longer says "background", launchers print a Turkish missing-binary message. No behaviour change. | Lay users cannot tell an optional service snippet from a required step; the visible-window rule must be the only reading. See [`docs/ASKED/no-os-service.md`](./ASKED/no-os-service.md). |
| A-3 | Silent-probe login limits (2026-12-12, agent; approved by Mefamex the same day) | After 3 consecutive silent-probe logins without internet, at most one every 15 minutes instead of stopping for good. | An upstream outage looks the same as a logged-out network; a full stop would leave an unattended `run` offline, no limit would keep hitting the portal. |
| A-4 | Connectivity probe limit (2026-12-19, agent; released in v0.1.7, PR #23) | 10 s for the probe, 20 s for portal requests. | A silent network never answers, so a longer wait only delays the login; the portal itself was seen answering in 5 s. |

- **Developer Approval:** V-1 ... V-10 approved by Mefamex (2026-12-09).

### Decisions of 2026-12-09 (evening)

| No | Parameter / Area | Chosen Decision | Who / Why |
| :--- | :--- | :--- | :--- |
| D-11 | `logout` | `gsbwifi-alive logout` and `check --test-logout` use the portal's End Session (PrimeFaces POST), not `GET /logout`; `Portal.Logout` and `GSBWIFI_LOGOUT_URL` stay for compatibility. Live test only together with Mefamex. | Mefamex: "logout onaylıyorum ama şimdi test etme. ben gelince beraber test ederiz." `/logout` does not end the internet session. |
| D-12 | `quota` | Read-only `gsbwifi-alive quota` (+ `--json`): both packages, numeric MB, raw dates and remaining time, no PII; never ends the session. | Mefamex: "kota onaylıyorum". |
| D-13 | Persistent quota | Quota in `status` / `check` / `plugin.Status` as additive fields (`quota_packages`, `last_quota_check_at`, `quota_stale`, `quota_error`), `schema_version` stays 1; refreshed every 5 minutes only while `run` is open; last known values kept on failure. Revision 2026-12-11: random 15-30 minute gap ([portal-quota](./ASKED/portal-quota.md)). | Approved by Mefamex (persistent quota integration). |
| D-14 | Service / autostart | Never. The app does its job only while it is open. | Mefamex: never start it as a service; it works whenever the app is open. |
| D-15 | Update check | Notify only by default (`update` and healthy-only background notice in `run`), plus explicit `gsbwifi-alive update --apply` self-update verified against `checksums.txt` SHA-256 over HTTPS; on by default, opt-out setting. | Agent (2026-12-09), revised by Mefamex (2026-12-13) to allow explicit verified self-update. Revision 2026-12-31 (Mefamex: "aynı wifiSentinel'deki gibi"): official builds update themselves after 72 h, on by default (`auto_update`). Revision 2026-12-31 (Mefamex): no signature check; SHA-256, candidate self-test, 72 h wait and way back stay (Q-1 closed). |
| D-16 | Go minimum | Go 1.25 (x/sys v0.44.0 for GO-2026-5024); x/term not bumped (needs Go 1.26). Revision 2026-12-19: minimum Go 1.26, all dependencies raised by hand instead of merging the Dependabot PRs; release binaries are built with the newest stable Go. | Agent; security fix with the smallest toolchain jump. Revision: asked for by Mefamex. |
| D-17 | Community PRs #1, #2 | Squash-merged. | Mefamex: "Evet, merge et". |
| D-19 | Older Python implementation (was Q-2) | Removed from the developer machine (moved to the trash) on 2026-12-11; it never had a GitHub repository. Legacy Python-style CLI flags stay as aliases. | Mefamex: "bunu repodan da silebilirsin bilgisayarimdan da". |
| D-18 | Push / release | The agent may push to `main` without asking; tag and GitHub release are done together with Mefamex at the end of the day. Revision 2026-12-11: v0.1.3 may be published before the live test ("hatta release bile yayınlayabiliriz"). Revision 2026-12-16: larger work goes through pull requests so it stays visible in the history; Mefamex decides on merge and release. | Mefamex (2026-12-09); "evet hepsini yap ama pr açarak yap ki geçmiş kayıtlarda da görünsün ne yaptığımız." (2026-12-16). |
| D-20 | Quota forecast and daily totals | `run` keeps quota reads and 31 days of totals in `history.json` on the computer; additive JSON fields, `schema_version` stays 1. | Approved by Mefamex with the 2026-12-16 proposal list. |
| D-21 | Code signing | No paid certificate. Releases carry only the maintainer's own signature: an SSH signature of `checksums.txt`, made on the maintainer computer. | Mefamex (2026-12-27): "ücretli sertifika alınmasın. imza olarak sadece benim imzam atılsın o kadar".  Revision 2026-12-31 (Mefamex): the maintainer signature is removed completely; a lost or far-away private key must not block releases or updates. Releases carry `checksums.txt` and the build attestation only. |

---

## 3. Decided Gate

One line per decided topic; details in `docs/ASKED/`.

- **End Session logout:** `logout` uses the portal's End Session, not `GET /logout`; live test only with Mefamex. ([end-session-logout](./ASKED/end-session-logout.md))
- **Portal quota:** read-only `quota` + persistent status, random 15-30 minute refresh while `run` is open. ([portal-quota](./ASKED/portal-quota.md))
- **Credential re-ask:** the double-click window tries new credentials once after first setup and asks again in place whenever they are rejected. ([credential-reask](./ASKED/credential-reask.md))
- **No OS service:** never a service or autostart. ([no-os-service](./ASKED/no-os-service.md))
- **Console output:** warnings stay on screen in a short, one-value-per-line form; the log file is unchanged. ([console-output](./ASKED/console-output.md))
- **Automatic update:** as in wifiSentinel: on by default, 72 hours after first sight, way back if the new version fails; no maintainer signature (Q-1 closed). ([auto-update](./ASKED/auto-update.md))
