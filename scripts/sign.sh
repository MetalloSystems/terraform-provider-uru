#!/bin/sh
# Signs a release's SHA256SUMS with the release signing key: a detached binary
# signature next to it, <sums>.sig, which Terraform and OpenTofu check against
# the public key the registry serves. Verifies the signature before it exits.
#
#   scripts/sign.sh <version> <out-dir>
#
#   GNUPGHOME       holds the release signing key and no other secret key
#   GPG_PASSPHRASE  the key's passphrase, if it has one
set -eu

[ $# -eq 2 ] || { echo "usage: $0 <version> <out-dir>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
version=$1
check_version "$version"
sums=$2/terraform-provider-uru_${version}_SHA256SUMS
[ -f "$sums" ] || { echo "no $sums: run scripts/build.sh first" >&2; exit 2; }

fpr=$(signing_fingerprint)
rm -f "$sums.sig"
printf '%s' "${GPG_PASSPHRASE:-}" | gpg --batch --yes --pinentry-mode loopback --passphrase-fd 0 \
	--local-user "$fpr" --detach-sign --output "$sums.sig" "$sums"
gpg --batch --verify "$sums.sig" "$sums"
echo "signed $(basename "$sums") with $fpr"
