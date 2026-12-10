# Portal quota

> **Active Decision (2026-12-09):** Add a read-only `quota` command and keep the last quota in `status`, refreshed every 5 minutes only while `run` is open.  
> **Scope / Impact:** `internal/portal/quota*.go`, `internal/daemon/quota.go`, `internal/plugin/quota.go`, `status --json` (additive fields)

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-09 - Show portal quota in the app?
- **Question:** The portal's "Kota Bilgileri" tab shows two packages with total/remaining MB, dates and remaining time. Add it as a one-shot `quota` command, and also as persistent status?
- **Options:** A: `quota` command only / B: `check --quota` / C: also persistent in `status` with periodic refresh
- **Decision:** A and C: read-only `quota` (+ `--json`), plus additive status fields refreshed every 5 minutes while the app is open.
- **Rationale:** The portal itself refreshes quota every 5 minutes; no OS service (see `no-os-service.md`).
- **Raw Answer:** "kota onaylıyorum. ... kalı kota entegrasyonu da onayluyoruym." (source: OpenCode chat)
- **Decided By:** Developer
- **Status:** Active
