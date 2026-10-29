#!/bin/sh
# Prints the release a version is compared with in its CHANGELOG entry, among the
# tags reachable from HEAD, or nothing when there is none: for a final release the
# newest final release below it, so its entry covers everything since, release
# candidates included, and for a release candidate the newest release of any kind
# below it. A final release with no final release before it is compared with the
# earliest release there is, so its entry covers everything since the provider first
# shipped. A release candidate sorts below its final release, and its number sorts
# as a number (rc.10 above rc.2).
#
#   scripts/previous-version.sh <version>
set -eu

[ $# -eq 1 ] || { echo "usage: $0 <version>" >&2; exit 2; }

# A sortable string: major, minor, patch, 0 for an rc or 1 for a final, the rc number.
key() {
	printf '%s\n' "$1" | awk -F'[.-]' '{ rc = ($4 == "rc") ? $5 : -1; printf "k%05d%05d%05d%d%05d\n", $1, $2, $3, (rc < 0), (rc < 0 ? 0 : rc) }'
}
below() {
	awk -v a="$1" -v b="$2" 'BEGIN { exit !(a < b) }'
}

current=$(key "$1")
finals_only=1
case $1 in *-rc.*) finals_only= ;; esac
best=
bestkey=
earliest=
earliestkey=
for tag in $(git tag --merged HEAD --list 'v*'); do
	version=${tag#v}
	printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' || continue
	k=$(key "$version")
	below "$k" "$current" || continue
	if [ -z "$earliestkey" ] || below "$k" "$earliestkey"; then
		earliest=$version
		earliestkey=$k
	fi
	if [ -n "$finals_only" ]; then
		case $version in *-rc.*) continue ;; esac
	fi
	if [ -z "$bestkey" ] || below "$bestkey" "$k"; then
		best=$version
		bestkey=$k
	fi
done
if [ -z "$best" ] && [ -n "$finals_only" ]; then
	best=$earliest
fi
[ -z "$best" ] || printf '%s\n' "$best"
