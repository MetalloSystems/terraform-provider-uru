#!/bin/sh
# Creates the GitHub Release of a version: titled v<version>, with its CHANGELOG
# entry as the notes and the signed release files built from the tag
# (scripts/build.sh, scripts/sign.sh) as its assets, a pre-release for a release
# candidate, and not the latest release when the version is not on main (a
# patch of an older release line). This is the release the Terraform and
# OpenTofu registries read. Does nothing when the Release exists, so it also
# backfills a tag that has none.
#
#   scripts/github-release.sh <version>
#
# Needs docker, gpg, the gh CLI and GH_TOKEN with contents: write, and the
# signing key in GNUPGHOME (see scripts/sign.sh).
#
#   URU_PROVIDER_DRY_RUN=1  build from the working tree if the tag is missing,
#                           sign only if GNUPGHOME holds a key, and print the gh
#                           command instead of running it, and the notes
#   URU_PROVIDER_KEEP_DIST  a directory to copy the release files to, for a
#                           rehearsal against a local registry
set -eu

[ $# -eq 1 ] || { echo "usage: $0 <version>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
version=$1
tag=v$version

dry=${URU_PROVIDER_DRY_RUN:-}
if [ "$dry" != 1 ] && gh release view "$tag" >/dev/null 2>&1; then
	echo "$tag already has a GitHub Release: nothing to do"
	exit 0
fi

mkdir -p .cache
work=$(mktemp -d .cache/github-release.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir "$work/src"
if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	git archive "$tag" | tar -x -C "$work/src"
else
	git ls-files -z | xargs -0 tar -cf - | tar -x -C "$work/src"
fi
scripts/changelog-entry.sh "$version" "$work/src/CHANGELOG.md" >"$work/notes.md"

scripts/build.sh "$version" "$work/src" "$work/dist"
if [ "$dry" != 1 ] || gpg --batch --list-secret-keys 2>/dev/null | grep -q .; then
	scripts/sign.sh "$version" "$work/dist"
fi
if [ -n "${URU_PROVIDER_KEEP_DIST:-}" ]; then
	mkdir -p "$URU_PROVIDER_KEEP_DIST"
	cp "$work"/dist/* "$URU_PROVIDER_KEEP_DIST/"
fi

flags=
case $version in
*-rc.*) flags=" --prerelease" ;;
*)
	# main's releases are the latest one. A release line's patches are not.
	git merge-base --is-ancestor "$tag" origin/main 2>/dev/null || flags=" --latest=false"
	;;
esac

if [ "$dry" = 1 ]; then
	echo "dry run: gh release create $tag --title $tag --notes-file <the CHANGELOG entry of $version> --verify-tag$flags <the release files>"
	ls -1 "$work/dist"
	cat "$work/notes.md"
	exit 0
fi
# shellcheck disable=SC2086 # the flags are meant to split
gh release create "$tag" --title "$tag" --notes-file "$work/notes.md" --verify-tag $flags "$work"/dist/*
