#!/bin/sh
# Publishes a version to the registry at registry.metallo.systems: uploads the
# files of its GitHub Release and the docs at its tag to the registry's R2
# bucket through R2's S3 API, then its release.json, which is what makes the
# registry serve the version. Does nothing when the bucket holds the version's
# release.json already, so a rerun backfills a version that missed it. It asks
# the bucket, not the hostname, which Cloudflare Access keeps private until launch.
#
#   scripts/registry-publish.sh <version>
#
# Without the R2 credentials it fails: while the repository is private the
# registry is the only way to install the provider.
#
# release.json carries the public half of the key in GNUPGHOME, so a backfill
# after the signing key changed would serve the new key with old signatures.
#
#   ACCESS_KEY_ID          R2 API token's access key, with Object Read and Write
#   SECRET_ACCESS_KEY      and its secret, on the bucket only
#   S3_API_ENDPOINT        the account's S3 API, https://<account id>.r2.cloudflarestorage.com
#   GNUPGHOME              holds the release signing key, whose public half
#                          the registry hands to Terraform
#   GH_TOKEN               token that can read the GitHub Release
#   URU_REGISTRY_BUCKET    the bucket (default uru-registry)
#   URU_REGISTRY_DIST      a directory: upload the files there and the docs of
#                          the working tree instead of the GitHub Release's
#   URU_REGISTRY_NETWORK   a docker network the S3 client joins, to reach a
#                          local S3 server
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
dist=${URU_REGISTRY_DIST:-}
net=${URU_REGISTRY_NETWORK:+--network $URU_REGISTRY_NETWORK}

if [ -z "${ACCESS_KEY_ID:-}" ] || [ -z "${SECRET_ACCESS_KEY:-}" ] || [ -z "${S3_API_ENDPOINT:-}" ]; then
	echo "::error::ACCESS_KEY_ID, SECRET_ACCESS_KEY or S3_API_ENDPOINT is not set: $tag cannot be published to registry.metallo.systems" >&2
	exit 1
fi
AWS_ACCESS_KEY_ID=$ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY=$SECRET_ACCESS_KEY AWS_ENDPOINT_URL=$S3_API_ENDPOINT
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_ENDPOINT_URL

# Only a 404 means the version is missing. Any other failure, such as a
# refused credential, stops here rather than uploading over a version.
if out=$(aws_env=$net run_aws s3api head-object --bucket "$bucket" --key "$prefix/release.json" 2>&1); then
	echo "bucket $bucket already has $version: nothing to do"
	exit 0
fi
case $out in
*"(404)"*) ;;
*)
	echo "::error::cannot read $prefix/release.json in bucket $bucket: $out" >&2
	exit 1
	;;
esac

mkdir -p .cache
work=$(mktemp -d .cache/registry.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir "$work/files" "$work/docs"
if [ -n "$dist" ]; then
	cp "$dist"/* "$work/files/"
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

node_env="-v $root/$work:/work" run_node \
	sh -c 'node src/release-json.js "$1" /work/files "$2" /work/signing-key.asc >/work/release.json' sh "$version" "$fpr"
aws_env="-v $root/$work:/work --entrypoint sh $net" run_aws -c '
	while read -r key file type; do
		aws s3api put-object --bucket "$1" --key "$key" --body "/work/$file" --content-type "$type" >/dev/null || exit 1
	done </work/uploads' sh "$bucket"
echo "published $version to bucket $bucket"
