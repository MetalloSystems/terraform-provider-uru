#!/bin/sh
# Tests the registry Worker, then deploys it with wrangler (registry/wrangler.toml
# names the Worker, its domain and its R2 bucket), in the pinned Node image.
#
#   CLOUDFLARE_API_TOKEN=... CLOUDFLARE_ACCOUNT_ID=... NODE_AUTH_TOKEN=... scripts/registry-deploy.sh
#
# The bucket must exist first: npx wrangler r2 bucket create uru-registry. Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
: "${CLOUDFLARE_API_TOKEN:?}" "${CLOUDFLARE_ACCOUNT_ID:?}"
node_dev=1 node_env="-e CLOUDFLARE_API_TOKEN -e CLOUDFLARE_ACCOUNT_ID" run_node sh -c 'npm test && npx wrangler deploy'
