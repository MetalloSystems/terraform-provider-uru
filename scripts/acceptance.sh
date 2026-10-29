#!/bin/sh
# Runs the acceptance tests (TestAcc*) in the pinned Go image against a running
# control plane, as the service account given.
#
#   URU_URL=... URU_CLIENT_ID=... URU_CLIENT_SECRET=... scripts/acceptance.sh
#
# DOCKER_NETWORK_ARGS is added to `docker run`: `--network host` on Linux, where
# the control plane listens on the host's loopback. Elsewhere leave it empty and
# give a URL the container can reach, such as http://host.docker.internal:PORT.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
: "${URU_URL:?}" "${URU_CLIENT_ID:?}" "${URU_CLIENT_SECRET:?}"
go_env="${DOCKER_NETWORK_ARGS:-} -e TF_ACC=1 -e URU_URL -e URU_CLIENT_ID -e URU_CLIENT_SECRET" \
	run_go go test -count=1 -run '^TestAcc' -v ./...
