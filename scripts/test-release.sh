#!/bin/sh
# Proves the release scripts: the previous release is found right, the CHANGELOG
# entry lists deprecations and what else changed between two small fixture specs
# (tests/fixtures), a version's entry is cut out of the CHANGELOG right, and each
# kind of release gets the right GitHub Release command.
#
#   scripts/test-release.sh
#
# Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The release a version is compared with: a final release with the previous final
# release, or with the earliest release when it is the first final, a release
# candidate with the newest release of any kind below it. Release candidates sort
# below their final release, and by number.
history() {
	name=$1
	shift
	mkdir "$tmp/$name"
	(
		cd "$tmp/$name"
		git init -q
		git -c commit.gpgsign=false -c user.name=test -c user.email=test@example.com commit -q --allow-empty -m test
		for v in "$@"; do git -c tag.gpgsign=false tag "v$v"; done
	)
}
previous() {
	got=$(cd "$tmp/$1" && "$root/scripts/previous-version.sh" "$2")
	[ "$got" = "$3" ] || fail "in $1 the release before $2 is '$got', want '$3'"
}
history mixed 0.5.0 0.5.1 0.6.0-rc.2 0.6.0-rc.10 0.6.0-rc.1
previous mixed 0.6.0 0.5.1
previous mixed 0.6.0-rc.10 0.6.0-rc.2
previous mixed 0.6.0-rc.2 0.6.0-rc.1
previous mixed 0.6.0-rc.1 0.5.1
previous mixed 0.5.1 0.5.0
previous mixed 0.5.0 ""
previous mixed 0.7.0 0.5.1
previous mixed 0.7.0-rc.1 0.6.0-rc.10
history rcs 0.6.0-rc.1 0.6.0-rc.2
previous rcs 0.6.0 0.6.0-rc.1
previous rcs 0.6.0-rc.2 0.6.0-rc.1
previous rcs 0.6.0-rc.1 ""
history rcs-then-final 0.6.0-rc.1 0.6.0-rc.2 0.6.0
previous rcs-then-final 0.7.0 0.6.0
previous rcs-then-final 0.7.0-rc.1 0.6.0
previous rcs-then-final 0.6.0 0.6.0-rc.1
history final-rc-final 0.5.0 0.6.0-rc.1 0.6.0
previous final-rc-final 0.6.0 0.5.0
previous final-rc-final 0.7.0 0.6.0
history none
previous none 0.6.0 ""

# The CHANGELOG entry.
fixtures=$root/tests/fixtures
entry=$("$root/scripts/changelog.sh" 0.6.0 "$fixtures/spec-new.json" 0.5.0 "$fixtures/spec-old.json")
has() { printf '%s\n' "$entry" | grep -Fqx -- "$1" || fail "the entry lacks the line: $1"; }
has "## 0.6.0"
has "Built from the Uru 0.6 release line."
has "Supports: Uru 0.6.x."
has "### Deprecations"
has '- `GET /things`: endpoint deprecated'
has '- `GET /things`: response property `data/legacy` deprecated'
has '- `GET /gadgets`: endpoint deprecated with sunset date `2027-01-01`'
has "### API changes since 0.5.0"
has "#### GET /widgets"
has "- endpoint added"
printf '%s\n' "$entry" | grep -Fq "Info" && fail "the entry has oasdiff's Info footer"
same=$("$root/scripts/changelog.sh" 0.6.1 "$fixtures/spec-new.json" 0.6.0 "$fixtures/spec-new.json")
printf '%s\n' "$same" | grep -Fqx "No API changes." || fail "the same spec twice should say: No API changes."
printf '%s\n' "$same" | grep -Fq "### Deprecations" && fail "the same spec twice has Deprecations"
sed 's/Fixture API/Fixture API renamed/' "$fixtures/spec-new.json" >"$tmp/spec-renamed.json"
renamed=$("$root/scripts/changelog.sh" 0.6.1 "$tmp/spec-renamed.json" 0.6.0 "$fixtures/spec-new.json")
printf '%s\n' "$renamed" | grep -Fqx "No API changes." || fail "specs that differ without an API change should say: No API changes."
# A first final after release candidates: everything since the first of them, and
# what that one already deprecated.
first_final=$("$root/scripts/changelog.sh" 0.6.0 "$fixtures/spec-new.json" 0.6.0-rc.1 "$fixtures/spec-old.json")
printf '%s\n' "$first_final" | grep -Fqx "### API changes since 0.6.0-rc.1" || fail "a first final should compare with the first rc"
printf '%s\n' "$first_final" | grep -Fqx '#### GET /widgets' || fail "a first final should list what changed since the first rc"
already=$("$root/scripts/changelog.sh" 0.6.0 "$fixtures/spec-new.json" 0.6.0-rc.1 "$fixtures/spec-new.json")
printf '%s\n' "$already" | grep -Fqx -- '- `GET /things`: endpoint deprecated, already in 0.6.0-rc.1' || fail "a first final should list what the first rc already deprecated"
printf '%s\n' "$already" | grep -Fqx -- '- `GET /gadgets`: endpoint deprecated with sunset date `2027-01-01`, already in 0.6.0-rc.1' || fail "a first final should list a sunset deprecation of the first rc"
printf '%s\n' "$already" | grep -Fqx "No API changes." || fail "the same spec as the first rc should say: No API changes."
rc=$("$root/scripts/changelog.sh" 0.6.0-rc.2 "$fixtures/spec-new.json" 0.6.0-rc.1 "$fixtures/spec-new.json")
printf '%s\n' "$rc" | grep -Fq "already in" && fail "a release candidate lists what the previous one already deprecated"
first=$("$root/scripts/changelog.sh" 0.6.0 "$fixtures/spec-new.json")
printf '%s\n' "$first" | grep -Fqx "First release of this provider." || fail "the first release should say so"
major=$("$root/scripts/changelog.sh" 2.1.0 "$fixtures/spec-new.json")
printf '%s\n' "$major" | grep -Fqx "Supports: Uru 2.x and 1.x." || fail "from Uru 2 an SDK supports N and N-1"

# The notes of a GitHub Release: one version's CHANGELOG entry, from its heading to the
# next, and the gh command of each kind of release, in a repository of its own whose
# build and signing are stubbed, as they need the provider's source and a key.
mkdir "$tmp/notes"
cat >"$tmp/notes/CHANGELOG.md" <<'MD'
# Changelog

Intro.

## 0.6.0

Built from the Uru 0.6 release line.

### Deprecations

- one

## 0.6.0-rc.1

First.

## 0.5.1

Patch.
MD
entry_of() { "$root/scripts/changelog-entry.sh" "$1" "$tmp/notes/CHANGELOG.md"; }
[ "$(entry_of 0.6.0)" = "Built from the Uru 0.6 release line.

### Deprecations

- one" ] || fail "the entry of 0.6.0 is wrong: $(entry_of 0.6.0)"
[ "$(entry_of 0.6.0-rc.1)" = "First." ] || fail "the entry of 0.6.0-rc.1 is wrong"
[ "$(entry_of 0.5.1)" = "Patch." ] || fail "the last entry is wrong"
if "$root/scripts/changelog-entry.sh" 0.9.9 "$tmp/notes/CHANGELOG.md" 2>/dev/null; then fail "a version without an entry should fail"; fi

repo=$tmp/release-repo
mkdir "$repo"
cp -R "$root/scripts" "$repo/scripts"
cp "$tmp/notes/CHANGELOG.md" "$repo/CHANGELOG.md"
printf '#!/bin/sh\nmkdir -p "$3" && touch "$3/terraform-provider-uru_$1_linux_amd64.zip" "$3/terraform-provider-uru_$1_SHA256SUMS"\n' >"$repo/scripts/build.sh"
printf '#!/bin/sh\ntouch "$2/terraform-provider-uru_$1_SHA256SUMS.sig"\n' >"$repo/scripts/sign.sh"
(
	cd "$repo"
	git init -q -b main
	git add -A
	git -c commit.gpgsign=false -c user.name=test -c user.email=test@example.com commit -q -m main
	git -c tag.gpgsign=false tag v0.6.0
	git -c tag.gpgsign=false tag v0.6.0-rc.1
	git update-ref refs/remotes/origin/main HEAD
	git checkout -q -b release/0.5
	git -c commit.gpgsign=false -c user.name=test -c user.email=test@example.com commit -q --allow-empty -m patch
	git -c tag.gpgsign=false tag v0.5.1
)
mkdir -m 700 "$tmp/no-gnupg"
gh_command() { (cd "$repo" && URU_PROVIDER_DRY_RUN=1 GNUPGHOME="$tmp/no-gnupg" scripts/github-release.sh "$1" | grep '^dry run: gh'); }
[ "$(gh_command 0.6.0)" = "dry run: gh release create v0.6.0 --title v0.6.0 --notes-file <the CHANGELOG entry of 0.6.0> --verify-tag <the release files>" ] || fail "the release of a version on main is wrong: $(gh_command 0.6.0)"
[ "$(gh_command 0.6.0-rc.1)" = "dry run: gh release create v0.6.0-rc.1 --title v0.6.0-rc.1 --notes-file <the CHANGELOG entry of 0.6.0-rc.1> --verify-tag --prerelease <the release files>" ] || fail "the release of a candidate is wrong: $(gh_command 0.6.0-rc.1)"
[ "$(gh_command 0.5.1)" = "dry run: gh release create v0.5.1 --title v0.5.1 --notes-file <the CHANGELOG entry of 0.5.1> --verify-tag --latest=false <the release files>" ] || fail "the release of a patch of an older line is wrong: $(gh_command 0.5.1)"
dry=$(cd "$repo" && URU_PROVIDER_DRY_RUN=1 GNUPGHOME="$tmp/no-gnupg" scripts/github-release.sh 0.6.0)
printf '%s\n' "$dry" | grep -Fqx -- "- one" || fail "the notes lack the entry"
printf '%s\n' "$dry" | grep -Fqx "terraform-provider-uru_0.6.0_linux_amd64.zip" || fail "the release lacks the built files"
if printf '%s\n' "$dry" | grep -Fq "SHA256SUMS.sig"; then fail "a dry run without a key signed the release"; fi

# A version named on the command line, already tagged, gets only its GitHub Release
# and registry entry, whatever spec/VERSION says: the way to finish a release whose
# Release or upload failed after Uru pushed the next spec. An untagged one is refused.
rerun=$tmp/rerun-repo
mkdir "$rerun"
cp -R "$root/scripts" "$rerun/scripts"
mkdir "$rerun/spec"
echo 0.6.0 >"$rerun/spec/VERSION"
printf '#!/bin/sh\necho "github-release $1"\n' >"$rerun/scripts/github-release.sh"
printf '#!/bin/sh\necho "registry-publish $1"\n' >"$rerun/scripts/registry-publish.sh"
(
	cd "$rerun"
	git init -q -b main
	git add -A
	git -c commit.gpgsign=false -c user.name=test -c user.email=test@example.com commit -q -m main
	git -c tag.gpgsign=false tag v0.5.1
)
got=$(cd "$rerun" && scripts/release.sh 0.5.1)
printf '%s\n' "$got" | grep -Fqx "github-release 0.5.1" || fail "a rerun of 0.5.1 did not create its GitHub Release: $got"
printf '%s\n' "$got" | grep -Fqx "registry-publish 0.5.1" || fail "a rerun of 0.5.1 did not publish it to the registry: $got"
if out=$(cd "$rerun" && scripts/release.sh 0.5.2 2>&1); then fail "a rerun of an untagged version should fail"; fi
printf '%s\n' "$out" | grep -Fq "v0.5.2 is not tagged" || fail "an untagged rerun should say so: $out"

# The registry is the only way to install the provider while the repository is
# private, so a release without the R2 credentials fails.
for missing in ACCESS_KEY_ID SECRET_ACCESS_KEY S3_API_ENDPOINT; do
	if out=$(
		export ACCESS_KEY_ID=key SECRET_ACCESS_KEY=secret S3_API_ENDPOINT=https://s3.invalid
		unset "$missing"
		"$root/scripts/registry-publish.sh" 0.6.0 2>&1
	); then
		fail "registry-publish.sh without $missing should fail"
	fi
	printf '%s\n' "$out" | grep -Fq "ACCESS_KEY_ID, SECRET_ACCESS_KEY or S3_API_ENDPOINT is not set" || fail "registry-publish.sh should name the missing credentials: $out"
done
echo RELEASE_SCRIPTS_OK
