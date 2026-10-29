#!/bin/sh
# Publishes a version to the registry at registry.metallo.systems: uploads the
# files of its GitHub Release and the docs at its tag to the registry's R2
# bucket, then its release.json, which is what makes the registry serve the
# version. Does nothing when the bucket holds the version's release.json
# already, so a rerun backfills a version that missed it. It asks the bucket,
# not the hostname, which Cloudflare Access keeps private until launch.
#
#   scripts/registry-publish.sh <version>
#
# Without Cloudflare credentials it fails: while the repository is private the
# registry is the only way to install the provider.
#
# release.json carries the public half of the key in GNUPGHOME, so a backfill
# after the signing key changed would serve the new key with old signatures.
#
#   CLOUDFLARE_API_TOKEN   token with Workers R2 Storage Bucket Item Write on the bucket
#   CLOUDFLARE_ACCOUNT_ID  the account that holds the bucket
#   GNUPGHOME              holds the release signing key, whose public half
#                          the registry hands to Terraform
#   GH_TOKEN               token that can read the GitHub Release
#   URU_REGISTRY_BUCKET    the bucket (default uru-registry)
#   URU_REGISTRY_LOCAL     a directory: upload to a local bucket kept there, from
#                          the files in URU_REGISTRY_DIST, for `wrangler dev --persist-to`
#
# Needs docker, gpg and the gh CLI.
set -eu

[ $# -eq 1 ] || { echo "usage: $0 <version>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
. "$root/scripts/pins.sh"
version=$1
check_version "$version"
tag=v$version
bucket=${URU_REGISTRY_BUCKET:-uru-registry}
prefix=providers/metallo/uru/$version
local_dir=${URU_REGISTRY_LOCAL:-}

if [ -n "$local_dir" ]; then
	mkdir -p "$local_dir"
	local_dir=$(cd "$local_dir" && pwd)
	where="--local --persist-to /state"
else
	where=--remote
	if [ -z "${CLOUDFLARE_API_TOKEN:-}" ] || [ -z "${CLOUDFLARE_ACCOUNT_ID:-}" ]; then
		echo "::error::CLOUDFLARE_API_TOKEN or CLOUDFLARE_ACCOUNT_ID is not set: $tag cannot be published to registry.metallo.systems" >&2
		exit 1
	fi
fi
state=${local_dir:+-v $local_dir:/state}

# wrangler exits non-zero for a missing object and for any other failure alike.
# Either way the upload below runs, and fails itself if the bucket is out of reach.
if node_env="$state -e CLOUDFLARE_API_TOKEN -e CLOUDFLARE_ACCOUNT_ID" run_node \
	sh -c 'npx wrangler r2 object get "$1" --pipe $2 >/dev/null 2>&1' sh "$bucket/$prefix/release.json" "$where"; then
	echo "bucket $bucket already has $version: nothing to do"
	exit 0
fi

mkdir -p .cache
work=$(mktemp -d .cache/registry.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir "$work/files" "$work/docs"
if [ -n "$local_dir" ]; then
	cp "${URU_REGISTRY_DIST:?}"/* "$work/files/"
	cp -R docs/. "$work/docs/"
else
	gh release download "$tag" --dir "$work/files"
	git archive "$tag" docs | tar -x -C "$work/docs" --strip-components=1
fi

fpr=$(signing_fingerprint)
gpg --batch --armor --export "$fpr" >"$work/signing-key.asc"

# What to upload, one "<key> <file under work> <content type>" per line, with
# release.json last: the registry serves a version only once that exists.
for f in "$work"/files/*; do
	name=$(basename "$f")
	case $name in
	*.zip) type=application/zip ;;
	*.json) type=application/json ;;
	*) type=application/octet-stream ;;
	esac
	echo "$prefix/$name files/$name $type"
done >"$work/uploads"
(cd "$work/docs" && find . -name '*.md' | sed 's|^\./||' | sort) | while read -r page; do
	echo "$prefix/docs/$page docs/$page text/markdown"
done >>"$work/uploads"
echo "$prefix/release.json release.json application/json" >>"$work/uploads"

node_env="-v $root/$work:/work $state -e CLOUDFLARE_API_TOKEN -e CLOUDFLARE_ACCOUNT_ID" run_node sh -c '
	node src/release-json.js "$1" /work/files "$2" /work/signing-key.asc >/work/release.json &&
	while read -r key file type; do
		npx wrangler r2 object put "$3/$key" --file "/work/$file" --content-type "$type" $4 || exit 1
	done </work/uploads' sh "$version" "$fpr" "$bucket" "$where"
echo "published $version to bucket $bucket ($where)"
