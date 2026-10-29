#!/bin/sh
# Proves the whole release path against the registry Worker, as Terraform and
# OpenTofu use it: builds a release of the working tree, signs it with a
# throwaway key, publishes it to a local bucket, runs the Worker on that bucket
# under wrangler dev, then has terraform init and tofu init install the
# provider from it (each checks SHA256SUMS.sig against the key the Worker
# serves) and validate a configuration with it. Checks the docs page too.
#
#   scripts/test-registry.sh
#
# The key lives in a GNUPGHOME of this run's own and is deleted at the end. It
# is a fixture and signs nothing else. It has a passphrase, as the release key
# does, so signing goes through GPG_PASSPHRASE the way a release does. Without
# gpg the test says so and exits 0 without testing. Needs docker.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
. "$root/scripts/pins.sh"
if ! command -v gpg >/dev/null; then
	echo "SKIP: scripts/test-registry.sh needs gpg, and there is none: the signed install was not tested" >&2
	exit 0
fi

version=1.2.3
mkdir -p .cache
tmp=$(cd "$(mktemp -d .cache/test-registry.XXXXXX)" && pwd)
# gpg-agent's socket path must stay short, which this checkout's may not be.
GNUPGHOME=$(mktemp -d "${TMPDIR:-/tmp}/gpg.XXXXXX")
export GNUPGHOME
net=uru-registry-test-$$
worker=$net-worker
cleanup() {
	docker rm -f "$worker" >/dev/null 2>&1 || true
	docker network rm "$net" >/dev/null 2>&1 || true
	gpgconf --kill gpg-agent 2>/dev/null || true
	rm -rf "$tmp" "$GNUPGHOME"
}
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

passphrase=test-passphrase-$$
gpg --batch --quiet --pinentry-mode loopback --passphrase "$passphrase" \
	--quick-gen-key "terraform-provider-uru test key" rsa3072 sign 1d
# The agent would otherwise remember the passphrase from the generation, and
# signing would pass without it.
gpgconf --kill gpg-agent
fpr=$(signing_fingerprint)
key_id=$(printf '%s' "$fpr" | cut -c25-40)

scripts/build.sh "$version" "$root" "$tmp/dist"
if GPG_PASSPHRASE=wrong scripts/sign.sh "$version" "$tmp/dist" >/dev/null 2>&1; then
	fail "sign.sh signed with a wrong passphrase"
fi
GPG_PASSPHRASE=$passphrase scripts/sign.sh "$version" "$tmp/dist"
URU_REGISTRY_LOCAL="$tmp/state" URU_REGISTRY_DIST="$tmp/dist" scripts/registry-publish.sh "$version"
again=$(URU_REGISTRY_LOCAL="$tmp/state" URU_REGISTRY_DIST="$tmp/dist" scripts/registry-publish.sh "$version")
printf '%s\n' "$again" | grep -Fqx "bucket uru-registry already has $version: nothing to do" ||
	fail "a second publish of $version uploaded again: $again"

docker network create "$net" >/dev/null
node_env="-d --name $worker --network $net --network-alias registry -v $tmp/state:/state" \
	run_node npx wrangler dev --ip 0.0.0.0 --port 8787 --persist-to /state \
	--local-upstream registry:8787 --upstream-protocol http >/dev/null

# Reads a URL from inside the network until the Worker answers.
fetch() {
	run --network "$net" "$node_image" node -e '
		const deadline = Date.now() + 120000;
		(async () => {
			for (;;) {
				try {
					const res = await fetch(process.argv[1]);
					process.stdout.write(await res.text());
					process.exit(res.ok ? 0 : 1);
				} catch (e) {
					if (Date.now() > deadline) throw e;
					await new Promise((r) => setTimeout(r, 1000));
				}
			}
		})();' "$1"
}
fetch http://registry:8787/.well-known/terraform.json >/dev/null || fail "the Worker never answered"

mkdir "$tmp/config"
cat >"$tmp/config/cli.tfrc" <<'EOF'
host "registry.metallo.systems" {
  services = {
    "providers.v1" = "http://registry:8787/v1/providers/"
  }
}
EOF
cat >"$tmp/config/main.tf" <<EOF
terraform {
  required_providers {
    uru = {
      source  = "registry.metallo.systems/metallo/uru"
      version = "$version"
    }
  }
}

data "uru_version" "current" {}
EOF

# Installs and validates with one client in a working directory of its own.
install() {
	name=$1
	image=$2
	dir=$tmp/$name
	cp -R "$tmp/config" "$dir"
	run --network "$net" -v "$dir:/work" -w /work -e TF_CLI_CONFIG_FILE=/work/cli.tfrc "$image" init -no-color >"$dir/init.log" 2>&1 ||
		{ cat "$dir/init.log" >&2; fail "$name init failed"; }
	cat "$dir/init.log"
	grep -Eq "Installed registry.metallo.systems/metallo/uru v$version \(.*key ID $key_id\)" "$dir/init.log" ||
		fail "$name did not install v$version signed with key $key_id"
	run --network "$net" -v "$dir:/work" -w /work -e TF_CLI_CONFIG_FILE=/work/cli.tfrc "$image" validate -no-color ||
		fail "$name could not run the installed provider"
}
install terraform "$terraform_image"
install tofu "$tofu_image"

docs=$(fetch http://registry:8787/uru/latest/docs) || fail "the docs page failed"
printf '%s\n' "$docs" | grep -q "<h1>Uru Provider</h1>" || fail "the docs page lacks the provider's heading"
printf '%s\n' "$docs" | grep -q "/uru/$version/docs/data-sources/version" || fail "the docs page lacks the data source's link"
echo REGISTRY_INSTALL_OK
