#!/bin/sh
# Regenerates docs/ from the provider's schema and examples/ with tfplugindocs,
# in the layout the Terraform and OpenTofu registries render. docs/ is never
# edited by hand.
#
#   scripts/generate.sh
#
# Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
run_go go tool tfplugindocs generate --provider-name uru --rendered-provider-name Uru --tf-version "$terraform_version"
