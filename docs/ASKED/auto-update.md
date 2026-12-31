# Automatic update

> **Active Decision (2026-12-31):** Official builds update themselves like wifiSentinel: on by default, 72 hours after a release was first seen, with a way back when the new version fails.  
> **Scope / Impact:** `internal/update`, `internal/supervisor`, `internal/selftest`, `run`, `update`, setting `auto_update`

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## History (newest first)

### 2026-12-31 - Signature check on every install
- **Question:** Releases from v0.1.12 carry `checksums.txt.sig`. Should the program require it before it installs anything?
- **Options:** A: require it for automatic and `--apply` installs / B: SHA-256 only, as in wifiSentinel
- **Decision:** A is implemented; awaiting approval (`docs/ASK.md` Q-1).
- **Rationale:** The SHA-256 comes from the same release as the archive, so it does not protect against a taken-over GitHub account. The signing key is not on GitHub.
- **Raw Answer:** none yet
- **Decided By:** Agent (awaiting developer approval)
- **Status:** Active, not approved yet

### 2026-12-31 - Update without asking?
- **Question:** Should gsbwifi-alive install new releases by itself?
- **Options:** Open-ended question
- **Decision:** Yes, with the design of wifiSentinel: automatic, on by default, 72 hours of waiting, restart in the same terminal, never a service. `update --apply` skips the wait.
- **Rationale:** Same behavior in both programs; the wait and the way back limit the harm of a bad release.
- **Raw Answer:** "aynı wifiSentinel'deki gibi" (source: chat)
- **Decided By:** Developer
- **Status:** Active
