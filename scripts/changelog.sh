#!/bin/sh
# Prints the CHANGELOG entry of a release: its heading, the Uru versions it
# supports, its deprecations, and what changed in the API since the previous
# release, from the two specs.
#
#   scripts/changelog.sh <version> <spec> [<previous-version> <previous-spec>]
#
# Without a previous release the entry says so and has no list. Needs docker.
set -eu

[ $# -eq 2 ] || [ $# -eq 4 ] || { echo "usage: $0 <version> <spec> [<previous-version> <previous-spec>]" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
version=$1
spec=$2
check_version "$version"
base=${version%%-*}
line=${base%.*}
major=${base%%.*}

# Before Uru 2 a provider release supports the release line it was built from. From Uru 2 on it
# supports the two newest majors.
if [ "$major" -lt 2 ]; then
	supports="Uru $line.x"
else
	supports="Uru $major.x and $((major - 1)).x"
fi

printf '## %s\n\nBuilt from the Uru %s release line.\n\nSupports: %s.\n' "$version" "$line" "$supports"

if [ $# -eq 2 ]; then
	printf '\n### API changes\n\nFirst release of this provider.\n'
	exit 0
fi
previous=$3
# A directory of its own, so two runs in one checkout never share files.
mkdir -p "$root/.cache"
work=$(mktemp -d "$root/.cache/changelog.XXXXXX")
trap 'rm -rf "$work"' EXIT
cp "$spec" "$work/new.json"
cp "$4" "$work/old.json"

# What changed from one spec to another, as markdown. oasdiff's own title and its
# Info footer are noise here. Its endpoint headings move down a level to sit under
# ours, and blank lines at its ends and doubled go.
changes() {
	run -v "$work:/s:ro" "$oasdiff_image" changelog "/s/$1" "/s/$2" -f markdown | awk '
		/^## Info/ { skip = 1 }
		skip || /^# / || /^## API Changes/ { next }
		/^### / { sub(/^### /, "#### ") }
		NF == 0 { if (started) pending = 1; next }
		{ if (pending) print ""; pending = 0; started = 1; sub(/^- +/, "- "); print }
	'
}

# What a list of changes marks deprecated, with its endpoint: "endpoint deprecated",
# "endpoint deprecated with sunset date ...", "response property ... deprecated".
deprecations() {
	awk -v suffix="$2" '
		/^#### / { endpoint = substr($0, 6) }
		/^- / && /deprecated/ { line = $0; sub(/^- +/, "", line); print "- `" endpoint "`: " line suffix }
	' "$1"
}

changes old.json new.json >"$work/body.md"
deprecations "$work/body.md" "" >"$work/deprecations.md"

# A first final release is compared with a release candidate. What that one already
# deprecated is no change since it, so it would never be listed: oasdiff lists it
# when the same spec is compared with a copy that has no deprecations.
case $version in
*-rc.*) ;;
*)
	case $previous in
	*-rc.*)
		sed 's/"deprecated": true/"deprecated": false/g' "$work/old.json" >"$work/old-plain.json"
		changes old-plain.json old.json >"$work/already.md"
		deprecations "$work/already.md" ", already in $previous" >>"$work/deprecations.md"
		;;
	esac
	;;
esac

if [ -s "$work/deprecations.md" ]; then
	printf '\n### Deprecations\n\n'
	cat "$work/deprecations.md"
fi

printf '\n### API changes since %s\n\n' "$previous"
if grep -Eq "^No changes (detected|to report)" "$work/body.md"; then
	echo "No API changes."
else
	cat "$work/body.md"
fi
