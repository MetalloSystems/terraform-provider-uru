#!/bin/sh
# Runs the acceptance tests (TestAcc*) in the pinned Go image against a running
# control plane, as the service account given.
#
#   URU_URL=... URU_CLIENT_ID=... URU_CLIENT_SECRET=... scripts/acceptance.sh
#
# DOCKER_NETWORK_ARGS is added to `docker run`: `--network host` on Linux, where
# the control plane listens on the host's loopback. Elsewhere leave it empty and
# give a URL the container can reach, such as http://host.docker.internal:PORT.
# URU_ACC_REFUSED_DISK_SERIAL is a disk serial the control plane's nodes refuse,
# which only a test control plane has: without it the test of a failed VM task
# is skipped.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
: "${URU_URL:?}" "${URU_CLIENT_ID:?}" "${URU_CLIENT_SECRET:?}"
go_env="${DOCKER_NETWORK_ARGS:-} -e TF_ACC=1 -e URU_URL -e URU_CLIENT_ID -e URU_CLIENT_SECRET -e URU_ACC_REFUSED_DISK_SERIAL" \
	run_go go test -count=1 -run '^TestAcc' -v ./...
