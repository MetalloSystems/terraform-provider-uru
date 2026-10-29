#!/bin/sh
# Proves the whole release path against the registry Worker, as Terraform and
# OpenTofu use it: builds a release of the working tree, signs it with a
# throwaway key, publishes it over the S3 API to a MinIO built from source,
# copies that bucket into a local one and runs the Worker on it under wrangler
# dev, then has terraform init and tofu init install the provider from it (each
# checks SHA256SUMS.sig against the key the Worker serves) and validate a
# configuration with it. Checks the docs page too.
#
#   scripts/test-registry.sh
#
# The key lives in a GNUPGHOME of this run's own and is deleted at the end. It
# is a fixture and signs nothing else. It has a passphrase, as the release key
# does, so signing goes through GPG_PASSPHRASE the way a release does. Without
# gpg the test says so and exits 0 without testing. Needs docker, and
# NODE_AUTH_TOKEN for the Worker's dev dependencies (scripts/pins.sh, run_node).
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
s3=$net-s3
cleanup() {
	docker rm -f "$worker" "$s3" >/dev/null 2>&1 || true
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
mkdir -p .cache/bin
run_go sh -c 'GOBIN=/repo/.cache/bin CGO_ENABLED=0 go install -trimpath "github.com/minio/minio@$1"' sh "$minio_commit"
docker network create "$net" >/dev/null
s3_user=test-access-key
s3_secret=test-secret-$$
run -d --name "$s3" --network "$net" --network-alias s3 -v "$root/.cache/bin/minio:/usr/local/bin/minio:ro" \
	-e MINIO_ROOT_USER="$s3_user" -e MINIO_ROOT_PASSWORD="$s3_secret" "$golang_image" minio server /tmp/data >/dev/null
AWS_ACCESS_KEY_ID=$s3_user AWS_SECRET_ACCESS_KEY=$s3_secret AWS_ENDPOINT_URL=http://s3:9000
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_ENDPOINT_URL
tries=0
until aws_env="--network $net" run_aws s3api create-bucket --bucket uru-registry >/dev/null 2>&1; do
	tries=$((tries + 1))
	[ "$tries" -lt 60 ] || fail "MinIO never answered"
	sleep 1
done

publish() {
	ACCESS_KEY_ID=$s3_user SECRET_ACCESS_KEY=$1 S3_API_ENDPOINT=http://s3:9000 URU_REGISTRY_NETWORK=$net \
		URU_REGISTRY_DIST="$tmp/dist" scripts/registry-publish.sh "$version"
}
if out=$(publish wrong-secret 2>&1); then fail "a publish with a refused credential succeeded: $out"; fi
printf '%s\n' "$out" | grep -Fq "cannot read providers/metallo/uru/$version/release.json in bucket uru-registry" ||
	fail "a publish with a refused credential should say it cannot read the bucket: $out"
publish "$s3_secret"
again=$(publish "$s3_secret")
printf '%s\n' "$again" | grep -Fqx "bucket uru-registry already has $version: nothing to do" ||
	fail "a second publish of $version uploaded again: $again"

# wrangler dev serves only a local bucket, so the Worker reads a copy of the
# S3 one, each object with the content type S3 holds for it.
mkdir "$tmp/mirror" "$tmp/state"
aws_env="--network $net -v $tmp/mirror:/mirror --entrypoint sh" run_aws -c '
	aws s3 sync --quiet s3://uru-registry /mirror/files &&
	aws s3api list-objects-v2 --bucket uru-registry --query "Contents[].Key" --output text | tr "\t" "\n" | while read -r key; do
		type=$(aws s3api head-object --bucket uru-registry --key "$key" --query ContentType --output text) || exit 1
		printf "%s %s\n" "$key" "$type"
	done >/mirror/index'
prefix=providers/metallo/uru/$version
for want in "$prefix/terraform-provider-uru_${version}_linux_amd64.zip application/zip" \
	"$prefix/terraform-provider-uru_${version}_SHA256SUMS application/octet-stream" \
	"$prefix/docs/index.md text/markdown" "$prefix/release.json application/json"; do
	grep -Fqx "$want" "$tmp/mirror/index" || fail "the bucket lacks $want: $(cat "$tmp/mirror/index")"
done
node_dev=1 node_env="-v $tmp/state:/state -v $tmp/mirror:/mirror" run_node sh -c '
	while read -r key type; do
		npx wrangler r2 object put "uru-registry/$key" --file "/mirror/files/$key" --content-type "$type" --local --persist-to /state >/dev/null || exit 1
	done </mirror/index'

node_dev=1 node_env="-d --name $worker --network $net --network-alias registry -v $tmp/state:/state" \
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
printf '%s\n' "$docs" | grep -q 'href="/assets/docs.css"' || fail "the docs page lacks its stylesheet"
css=$(fetch http://registry:8787/assets/docs.css) || fail "the Worker does not serve the docs stylesheet"
printf '%s\n' "$css" | grep -q -- "--background" || fail "the docs stylesheet lacks the design system's tokens"
printf '%s\n' "$css" | grep -Fq "url(./files/inter-latin-wght-normal.woff2)" || fail "the docs stylesheet does not load the font from ./files/"
fetch http://registry:8787/assets/files/inter-latin-wght-normal.woff2 >/dev/null || fail "the Worker does not serve the docs font"
echo REGISTRY_INSTALL_OK
