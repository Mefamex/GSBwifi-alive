# Release verification

> **What It Does:** Lets a user check that a downloaded release was built by this repository's workflow and signed by the maintainer.  
> **Status:** Active  
> **Private notes:** No  
> **Last verified:** 2026-12-27, commit `642c517` (v0.1.12: checksums, attestation and signature)  
> **Verification command:** `gh attestation verify checksums.txt --repo Mefamex/GSBwifi-alive` on the `checksums.txt` of the newest release -> exit code 0

<!-- Template: https://github.com/Mefamex/mfmx-project-conventions - latest version and other templates live there. -->

---

## 1. Invariants (DO NOT)

- Never put the signing key on GitHub, in CI or in the repository; only its public half is in `release-signers`.
- Never remove an old line from `release-signers`: older releases must stay verifiable.
- Never publish a draft whose release run is not fully green: its files may have no attestation.
- Never call this code signing; no paid certificate is used (`docs/ASK.md` D-21).
- Never publish without `checksums.txt.sig`: installed programs refuse an unsigned release.
- Never move or rewrite a published tag.

---

## 2. How It Works

1. A `v*` tag starts `.github/workflows/release.yml`: vet, tests, GoReleaser with the newest stable Go. The result is a draft release with six archives (Linux, macOS, Windows; amd64 and arm64) and `checksums.txt`.
2. The same run attests all archives and `checksums.txt` (GitHub build provenance; since v0.1.10).
3. The maintainer runs `scripts/sign-release.sh vX.Y.Z` before publishing: it downloads `checksums.txt`, verifies its attestation, signs it with an SSH key, checks the signature against `release-signers`, and uploads `checksums.txt.sig` (from v0.1.12).
4. The draft is published.
5. Users verify the attestation or the signature, then the SHA-256 of their archive.

---

## 3. Settings and Environment Variables

`GSBWIFI_SIGNING_KEY`: path of the signing key for `scripts/sign-release.sh` (default `~/.ssh/id_ed25519`). Not read by the program.

---

## 4. Limits and Gotchas

- SmartScreen and Gatekeeper still warn; neither check changes that.
- `update --apply` and the automatic update check signature and SHA-256 with the key built into the program ([`update-check`](./update-check.md)); versions up to v0.1.14 check the SHA-256 only. The attestation is never checked by the program.
- A new key goes into `release-signers` and `trustedSigners` (`internal/update/sshsig.go`; a test compares them) in a release still signed with the old key.
- Releases up to v0.1.9 have no attestation, up to v0.1.11 no signature. On 2026-12-27 the signing script had not run on a real release yet; v0.1.12 is the first. Revision 2026-12-27: v0.1.12 is the first signed release; the script ran on it.

---

## 5. How to Test

In a folder with the archive, `checksums.txt`, `checksums.txt.sig` and `release-signers`:

```bash
gh attestation verify <file> --repo Mefamex/GSBwifi-alive
ssh-keygen -Y verify -f release-signers -I mefamex -n file -s checksums.txt.sig < checksums.txt
sha256sum -c checksums.txt --ignore-missing
```

Windows and macOS forms: README section 4. Release configuration: `goreleaser check`, `make snapshot`.

---

## 6. Related Files

- `.github/workflows/release.yml`, `.goreleaser.yaml` - build, draft, attestation.
- `scripts/sign-release.sh`, `release-signers` - signature and public key.

---

## 7. Links

- **Decisions:** `docs/ASK.md` V-7, D-21
- **Open tasks:** "Release signature and attestation" in `docs/TODO.md` section 7
- **History:** `docs/TODO.DONE.md` and `docs/archive/todo.done/2026-12.md`
