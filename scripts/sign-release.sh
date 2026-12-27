#!/usr/bin/env bash
# Signs a release's checksums.txt with the maintainer's SSH key and uploads
# checksums.txt.sig. Run it on the maintainer's computer, before publishing the
# draft. The private key stays on this computer.
set -euo pipefail

tag=${1:?usage: scripts/sign-release.sh vX.Y.Z}
key=${GSBWIFI_SIGNING_KEY:-$HOME/.ssh/id_ed25519}
repo=Mefamex/GSBwifi-alive
signers=$(cd "$(dirname "$0")/.." && pwd)/release-signers
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

gh release download "$tag" --repo "$repo" --pattern checksums.txt --dir "$tmp"
# Sign only what the release workflow built: a replaced asset has no attestation.
gh attestation verify "$tmp/checksums.txt" --repo "$repo"
ssh-keygen -Y sign -f "$key" -n file "$tmp/checksums.txt"
# Refuse to upload a signature the published key does not accept.
ssh-keygen -Y verify -f "$signers" -I mefamex -n file -s "$tmp/checksums.txt.sig" <"$tmp/checksums.txt"
gh release upload "$tag" "$tmp/checksums.txt.sig" --repo "$repo" --clobber
