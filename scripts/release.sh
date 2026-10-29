#!/bin/sh
# Releases the provider for the version in spec/VERSION: regenerates docs/,
# validates, runs the tests, adds a CHANGELOG heading, commits all of it as
# "Provider <version>", tags v<version> on that commit and pushes both, then
# creates its signed GitHub Release (scripts/github-release.sh) and publishes it
# to registry.metallo.systems (scripts/registry-publish.sh). Never forces a push.
#
#   scripts/release.sh [<version>]
#
# A version that already has its tag only gets what it lacks of its GitHub
# Release and its registry entry, so a rerun backfills them. A version given on
# the command line must be tagged already, and gets only that: it finishes a
# release whose Release or upload failed after Uru pushed the next spec, which
# a rerun from spec/VERSION would no longer reach. The placeholder
# version 0.0.0 the repository starts from releases nothing. If validation or a
# test fails, nothing is committed or tagged.
#
#   URU_PROVIDER_DRY_RUN=1  commit and tag locally, push nothing, print the gh command
#
# Needs docker, gpg, the gh CLI and a checkout with its tags.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
. "$root/scripts/pins.sh"

version=${1:-$(cat spec/VERSION)}
check_version "$version"
tag=v$version
if [ $# -eq 1 ] && ! git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	echo "$tag is not tagged: only a tagged version can be finished by name" >&2
	exit 1
fi

if [ "$version" = 0.0.0 ]; then
	echo "spec/VERSION is the placeholder 0.0.0: nothing to release"
	exit 0
fi
if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	echo "$tag is already tagged"
	scripts/github-release.sh "$version"
	scripts/registry-publish.sh "$version"
	exit 0
fi

scripts/generate.sh
scripts/validate.sh
scripts/test-release.sh
scripts/test.sh

# The entry goes above the newest older one, or at the end of the file.
if ! grep -q "^## $version\$" CHANGELOG.md; then
	mkdir -p .cache
	work=$(mktemp -d .cache/release.XXXXXX)
	trap 'rm -rf "$work"' EXIT
	previous=$(scripts/previous-version.sh "$version")
	if [ -n "$previous" ]; then
		git show "v$previous:spec/openapi.json" >"$work/previous-spec.json"
		scripts/changelog.sh "$version" spec/openapi.json "$previous" "$work/previous-spec.json" >"$work/entry.md"
	else
		scripts/changelog.sh "$version" spec/openapi.json >"$work/entry.md"
	fi
	awk -v entry="$work/entry.md" '
		/^## / && !done { while ((getline l < entry) > 0) print l; print ""; done = 1 }
		{ print }
		END { if (!done) { print ""; while ((getline l < entry) > 0) print l } }' CHANGELOG.md >CHANGELOG.md.new
	mv CHANGELOG.md.new CHANGELOG.md
fi

git config user.name >/dev/null || git config user.name "Metallo Provider CI"
git config user.email >/dev/null || git config user.email "provider-ci@metallo.systems"
git add docs CHANGELOG.md
git commit --allow-empty -q -m "Provider $version"
git tag -a -m "Provider $version" "$tag"
git log -1 --stat --format='commit %H%n%s'
echo "tag $tag -> $(git rev-parse --short "$tag^{commit}")"

if [ "${URU_PROVIDER_DRY_RUN:-}" = 1 ]; then
	echo "dry run: nothing pushed"
	scripts/github-release.sh "$version"
	exit 0
fi
git push --atomic origin "HEAD:refs/heads/$(git rev-parse --abbrev-ref HEAD)" "refs/tags/$tag"
scripts/github-release.sh "$version"
scripts/registry-publish.sh "$version"
