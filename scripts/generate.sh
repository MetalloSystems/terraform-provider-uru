#!/bin/sh
# Regenerates docs/ from the provider's schema and examples/ with tfplugindocs,
# in the layout the Terraform and OpenTofu registries render. docs/ is never
# edited by hand.
#
#   scripts/generate.sh [<spec-path>]
#
# The provider's resources and data sources are built from spec/openapi.json.
# With <spec-path> that file is first replaced by it, as Uru's CI does to test
# the provider against a pull request's spec. Needs docker.
set -eu

[ $# -le 1 ] || { echo "usage: $0 [<spec-path>]" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
if [ $# -eq 1 ]; then
	cp "$1" "$root/spec/openapi.json"
fi
run_go go tool tfplugindocs generate --provider-name uru --rendered-provider-name Uru --tf-version "$terraform_version"
