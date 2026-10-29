#!/bin/sh
# Runs the provider's tests, which drive a real Terraform against a fake control
# plane, and the registry Worker's tests.
#
#   scripts/test.sh
#
# Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
run_go go test -count=1 ./...
run_node npm test
