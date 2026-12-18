# Portal quota

> **Active Decision (2026-12-11):** Add a read-only `quota` command and keep the last quota in `status`, refreshed after a random 15-30 minute gap only while `run` is open (was 5 minutes until 2026-12-11).  
> **Scope / Impact:** `internal/portal/quota*.go`, `internal/daemon/quota.go`, `internal/plugin/quota.go`, `status --json` (additive fields)

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-11 - Random refresh gap
- **Question:** After moving to 15 minutes, Mefamex asked for a random gap.
- **Options:** Open-ended question
- **Decision:** Each refresh waits a random 15-30 minutes; quota older than 30 minutes is stale. Cookie reuse is still checked in the live test (2026-12-19: not checked yet, moved to the backlog in `docs/TODO.md`).
- **Rationale:** No fixed login pattern on the portal; fewer logins (about 64 a day on average).
- **Raw Answer:** "15-30dk arası rasgele baksak nasıl olur. yine testte daha detaylı görürüz" (source: WhatsApp chat)
- **Decided By:** Developer
- **Status:** Active

### 2026-12-11 - Quota refresh interval
- **Question:** Every quota refresh is a fresh portal web login, so 5 minutes means about 288 logins a day; the portal might flag it and the effect on the internet session is untested. Raise the interval?
- **Options:** A: 15 min, look at reusing the session cookie in the live test / B: 30 min / C: keep 5 min until the live test
- **Decision:** A. 15 minutes now; cookie reuse is checked in the live test.
- **Rationale:** About 96 logins a day instead of 288; quota does not change fast enough to need more.
- **Raw Answer:** poll vote "15 dk'ya çıkar, çerezi testte bakarız" (source: WhatsApp chat)
- **Decided By:** Developer
- **Status:** Superseded - random gap by 2026-12-11 decision

### 2026-12-09 - Show portal quota in the app?
- **Question:** The portal's "Kota Bilgileri" tab shows two packages with total/remaining MB, dates and remaining time. Add it as a one-shot `quota` command, and also as persistent status?
- **Options:** A: `quota` command only / B: `check --quota` / C: also persistent in `status` with periodic refresh
- **Decision:** A and C: read-only `quota` (+ `--json`), plus additive status fields refreshed every 5 minutes while the app is open.
- **Rationale:** The portal itself refreshes quota every 5 minutes; no OS service (see `no-os-service.md`).
- **Raw Answer:** "kota onaylıyorum. ... kalı kota entegrasyonu da onayluyoruym." (source: OpenCode chat)
- **Decided By:** Developer
- **Status:** Superseded - interval changed by 2026-12-11 decision
