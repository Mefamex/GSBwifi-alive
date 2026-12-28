# Console output

> **Active Decision (2026-12-28):** Warnings and errors stay on screen, in a short form with one value per line; the log file keeps the full single-line records.
> **Scope / Impact:** `internal/logx/console.go`, `internal/logx/logger.go`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-28 - Hide the raw WARN lines in the `run` window?
- **Question:** While disconnected every failed check printed two long `level=WARN` lines beside the Turkish progress line.
- **Options:** keep as is / print only errors when the Turkish lines are shown
- **Decision:** Neither: keep them, but compact and readable, with values on separate lines.
- **Rationale:** The details stay visible without the noise.
- **Raw Answer:** "uzun uzun yazmak yerine biraz daha compact ve okunabilir şekilde yazılabilir. bazi değerler console ekraninda da alt alta olursa daha rahat okunur" (source: chat)
- **Decided By:** Developer
- **Status:** Active
