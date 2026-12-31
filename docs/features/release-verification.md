# Release verification

> **What It Does:** Lets a user check that a downloaded release was built by this repository's workflow.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-31, commit `bfee28b` (v0.1.15: `sha256sum` of the six archives; attestation of the archives and `checksums.txt`)  
> **Verification command:** `gh attestation verify checksums.txt --repo Mefamex/GSBwifi-alive` on the `checksums.txt` of the newest release -> exit code 0

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never publish a draft whose release run is not fully green: its files may have no attestation.
- Never move or rewrite a published tag.
- Check a draft completely before publishing: published releases are immutable since v0.1.15, so a wrong file needs a new version.

---

## 2. How It Works

1. A `v*` tag starts `.github/workflows/release.yml`: vet, tests, GoReleaser with the newest stable Go. The result is a draft release with six archives (Linux, macOS, Windows; amd64 and arm64) and `checksums.txt`.
2. The same run attests all archives and `checksums.txt` (GitHub build provenance; since v0.1.10).
3. The draft is checked and published; from then on GitHub keeps its tag and files unchanged.
4. Users verify the attestation, then the SHA-256 of their archive.

---

## 3. Settings and Environment Variables

None.

---

## 4. Limits and Gotchas

- SmartScreen and Gatekeeper still warn; neither check changes that.
- `update --apply` and the automatic update check SHA-256 only ([`update-check`](./update-check.md)). The attestation is never checked by the program.
- Releases up to v0.1.9 have no attestation. v0.1.12 to v0.1.14 also carry `checksums.txt.sig`, a maintainer signature that was dropped with v0.1.15 (its public key is `release-signers` in those tags).

---

## 5. How to Test

In a folder with the archive and `checksums.txt`:

```bash
gh attestation verify <file> --repo Mefamex/GSBwifi-alive
sha256sum -c checksums.txt --ignore-missing
```

Windows and macOS forms: README section 4. Release configuration: `goreleaser check`, `make snapshot`.

---

## 6. Related Files

- `.github/workflows/release.yml`, `.goreleaser.yaml` - build, draft, attestation.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-7, D-21, [`docs/ASKED/auto-update.md`](../ASKED/auto-update.md)
- **Open tasks:** "Release checksums and attestation" in `docs/TODO.md` section 7
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
