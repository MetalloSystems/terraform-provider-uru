#!/bin/sh
# Builds the release files of a version from a source tree, in the layout the
# Terraform and OpenTofu registries take from a GitHub Release:
#
#   terraform-provider-uru_<version>_<os>_<arch>.zip   one per platform in pins.sh,
#                                                      holding terraform-provider-uru_v<version>
#   terraform-provider-uru_<version>_manifest.json     terraform-registry-manifest.json
#   terraform-provider-uru_<version>_SHA256SUMS        of all of the above
#
#   scripts/build.sh <version> <source-dir> <out-dir>
#
# scripts/sign.sh signs the SHA256SUMS. Needs docker.
set -eu

[ $# -eq 3 ] || { echo "usage: $0 <version> <source-dir> <out-dir>" >&2; exit 2; }
root=$(cd "$(dirname "$0")/.." && pwd)
. "$root/scripts/pins.sh"
version=$1
check_version "$version"
src=$(cd "$2" && pwd)
mkdir -p "$3"
out=$(cd "$3" && pwd)
name=terraform-provider-uru

for platform in $platforms; do
	exe=
	[ "${platform%_*}" = windows ] && exe=.exe
	mkdir -p "$out/$platform"
	go_env="-v $out:/out -e CGO_ENABLED=0 -e GOOS=${platform%_*} -e GOARCH=${platform#*_}" \
		run_go go build -trimpath -ldflags "-s -w -X main.version=$version" -o "/out/$platform/${name}_v$version$exe" .
done

# python -m zipfile keeps each file's mode, and Terraform runs the provider
# with the execute bit the archive gives it.
for platform in $platforms; do
	exe=
	[ "${platform%_*}" = windows ] && exe=.exe
	run -v "$out:/out" -w "/out/$platform" "$python_image" \
		python -m zipfile -c "/out/${name}_${version}_$platform.zip" "${name}_v$version$exe"
	rm -rf "${out:?}/$platform"
done

cp "$src/terraform-registry-manifest.json" "$out/${name}_${version}_manifest.json"
run -v "$out:/out" -w /out "$golang_image" sh -c \
	"sha256sum ${name}_${version}_*.zip ${name}_${version}_manifest.json >${name}_${version}_SHA256SUMS"
ls -1 "$out"
