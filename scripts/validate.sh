#!/bin/sh
# Checks the tree: go.mod and mise.toml ask for the Go version pins.sh builds
# with, the Go files are gofmt'd, the module is tidy, vet passes, and the
# provider builds.
#
#   scripts/validate.sh
#
# Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
grep -qx "go $go_version" "$root/go.mod" || { echo "go.mod does not say go $go_version, as pins.sh builds with" >&2; exit 1; }
grep -qx "go = \"$go_version\"" "$root/mise.toml" || { echo "mise.toml does not pin go $go_version, as pins.sh builds with" >&2; exit 1; }
# Named paths, not ".": .cache/ holds the module cache.
run_go sh -c 'unformatted=$(gofmt -l main.go internal) && { [ -z "$unformatted" ] || { echo "not gofmt'"'"'d: $unformatted" >&2; exit 1; }; } &&
	go mod tidy -diff && go vet ./... && go build -o /dev/null . && echo PROVIDER_OK'
