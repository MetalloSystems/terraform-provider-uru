# Sourced by the other scripts. Every image is an exact tag plus its digest, so
# a tag moved upstream cannot change a build. The Go and Terraform versions are
# the ones mise.toml pins for local work: keep the two in step (validate.sh
# checks Go).
go_version=1.26.6
golang_image=golang:1.26.6-trixie@sha256:b75d466dd608587fd66cca705a307ba65b889827d06ad61d6a75f0482b51b7c7
# Zips the release archives.
python_image=python:3.15.1-slim@sha256:533b0b2f9b5d46fd097091cf826f27902f1d6c3bca714b6dc74551356aa97a51
# Writes the changelog of a release from two specs.
oasdiff_image=tufin/oasdiff:v1.33.0@sha256:6263a96dd2ef0726c54e21fea9b8e1607eac4841add0079324b424c1f52b819c
# Runs the registry Worker's tests and wrangler.
node_image=node:24.11.1-trixie-slim@sha256:4623e8ac1eb5f35b0a91b85424283c1b97a416a77375dfa6a2e9bfb0b2c351c9
# The Terraform the tests, tfplugindocs and scripts/test-registry.sh run: the
# binary of terraform_image, so nothing downloads Terraform at run time.
terraform_version=1.17.0
terraform_image=hashicorp/terraform:1.17.0@sha256:4d1b496a256f2989bccdb04b9104a4ede97234b10fba90259e173e905ec4fb58
tofu_image=ghcr.io/opentofu/opentofu:1.13.2@sha256:25bdfbe87000b8a88d44c7ef0cca53381da95f6203f7aed1e8cf5b81ecbe18eb
# Uploads a release to the registry's bucket through R2's S3 API.
aws_image=amazon/aws-cli:2.39.1@sha256:3517c17b5f01637df3b6184a4280fbcc36e4ea38105954cade628ff17bb9a7b9
# The S3 server scripts/test-registry.sh publishes to. MinIO publishes no
# images or binaries any more, so the test builds it from source at the commit
# of RELEASE.2025-10-15T17-29-55Z, which go install checks against the Go
# checksum database.
minio_commit=9e49d5e7a648f00e26f2246f4dc28e6b07f8c84a

# The platforms each release is built for, as GOOS_GOARCH.
platforms="darwin_amd64 darwin_arm64 linux_amd64 linux_arm64 windows_amd64 windows_arm64"

# A provider version is a Uru release version: MAJOR.MINOR.PATCH, or a release
# candidate MAJOR.MINOR.PATCH-rc.N.
check_version() {
	printf '%s\n' "$1" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' || {
		echo "version must be MAJOR.MINOR.PATCH or MAJOR.MINOR.PATCH-rc.N, got: $1" >&2
		exit 2
	}
}

# The containers run as the caller with HOME=/tmp, as a CI runner service may
# export no HOME.
run() {
	docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp "$@"
}

# Copies terraform_image's binary to .cache/ once, for run_go to mount.
terraform_bin() {
	tf_bin="$root/.cache/terraform-$terraform_version"
	[ -x "$tf_bin" ] && return 0
	mkdir -p "$root/.cache"
	tf_container=$(docker create "$terraform_image")
	docker cp "$tf_container:/bin/terraform" "$tf_bin.tmp" && docker rm -f "$tf_container" >/dev/null
	mv "$tf_bin.tmp" "$tf_bin"
}

# Runs a command with Go in the pinned image, on the tree at $src (default the
# repository) mounted at /repo. go_env adds docker arguments, such as -e GOOS=linux.
# The module and build caches stay in .cache/, which go ./... skips for its dot.
run_go() {
	mkdir -p "$root/.cache/go"
	terraform_bin
	# shellcheck disable=SC2086 # go_env is meant to split
	run -v "${src:-$root}:/repo" -v "$root/.cache/go:/cache" -w /repo \
		-v "$tf_bin:/usr/local/bin/terraform:ro" -e TF_ACC_TERRAFORM_PATH=/usr/local/bin/terraform \
		-e GOCACHE=/cache/build -e GOMODCACHE=/cache/mod -e "GOFLAGS=-buildvcs=false -modcacherw" ${go_env:-} \
		"$golang_image" "$@"
}

# Runs a command with Node in the pinned image, in a copy of registry/ with its
# locked runtime dependencies installed. A copy, so the install never replaces
# the node_modules a host `npm ci` made for its own platform. registry/ itself
# is at /registry. node_dev=1 installs the dev dependencies too, wrangler and
# what builds the docs stylesheet, among them @metallosystems/design, which
# GitHub Packages serves only to a token that can read it: NODE_AUTH_TOKEN.
run_node() {
	omit=--omit=dev
	if [ "${node_dev:-}" = 1 ]; then
		: "${NODE_AUTH_TOKEN:?must be a GitHub token that can read the @metallosystems/design package}"
		omit=
	fi
	# shellcheck disable=SC2086 # node_env is meant to split
	run -v "$root/registry:/registry" -e NODE_AUTH_TOKEN ${node_env:-} "$node_image" sh -c '
		mkdir /tmp/registry &&
		(cd /registry && tar --exclude=./node_modules --exclude=./.wrangler --exclude=./dist -cf - .) | tar -xf - -C /tmp/registry &&
		cd /tmp/registry && npm ci --no-audit --no-fund --silent '"$omit"' && "$@"' sh "$@"
}

# Runs the AWS CLI in the pinned image against the S3 API that AWS_ENDPOINT_URL
# names, with the AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY the caller exported.
# aws_env adds docker arguments.
run_aws() {
	# shellcheck disable=SC2086 # aws_env is meant to split
	run -e AWS_ACCESS_KEY_ID -e AWS_SECRET_ACCESS_KEY -e AWS_ENDPOINT_URL -e AWS_DEFAULT_REGION=auto \
		${aws_env:-} "$aws_image" "$@"
}

# The fingerprint of the one secret key in GNUPGHOME, the release signing key.
signing_fingerprint() {
	fprs=$(gpg --batch --with-colons --list-secret-keys | awk -F: '$1 == "sec" { want = 1; next } want && $1 == "fpr" { print $10; want = 0 }')
	[ "$(printf '%s\n' "$fprs" | grep -c .)" = 1 ] || {
		echo "GNUPGHOME must hold exactly one secret key, the release signing key: found $(printf '%s\n' "$fprs" | grep -c .)" >&2
		exit 1
	}
	printf '%s\n' "$fprs"
}
