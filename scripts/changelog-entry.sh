#!/bin/sh
# Prints one version's entry of a CHANGELOG, from the line after its heading to the
# line before the next heading, without the blank lines at its ends. Fails when the
# version has no entry.
#
#   scripts/changelog-entry.sh <version> [<changelog-file>]
set -eu

[ $# -ge 1 ] && [ $# -le 2 ] || { echo "usage: $0 <version> [<changelog-file>]" >&2; exit 2; }
version=$1
file=${2:-$(dirname "$0")/../CHANGELOG.md}

awk -v heading="## $version" '
	$0 == heading { inside = 1; found = 1; next }
	/^## / { inside = 0 }
	inside && NF == 0 { if (started) pending = 1; next }
	inside { if (pending) print ""; pending = 0; started = 1; print }
	END { exit !found }
' "$file" || { echo "$file has no entry for $version" >&2; exit 1; }
