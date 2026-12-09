#!/usr/bin/env bash
set -euo pipefail

usage() {
  printf 'usage: %s VERSION OUTPUT_DIRECTORY\n' "$0" >&2
}

if [[ "$#" -ne 2 ]]; then
  usage
  exit 2
fi

version="$1"
output_dir="$2"
semver_core='(0|[1-9][0-9]*)'
semver_identifier='(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)'
version_pattern="^v${semver_core}\\.${semver_core}\\.${semver_core}(-${semver_identifier}(\\.${semver_identifier})*)?$"
if [[ ! "${version}" =~ ${version_pattern} ]]; then
  printf 'TraceDelta release: version must look like v1.0.0 or v1.0.0-rc.1: %s\n' "${version}" >&2
  exit 2
fi
if [[ -e "${output_dir}" ]]; then
  printf 'TraceDelta release: output directory already exists: %s\n' "${output_dir}" >&2
  exit 2
fi

output_parent="$(dirname -- "${output_dir}")"
if [[ ! -d "${output_parent}" ]]; then
  printf 'TraceDelta release: output parent does not exist: %s\n' "${output_parent}" >&2
  exit 2
fi
output_parent="$(cd -- "${output_parent}" && pwd)"

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
staging_dir="$(mktemp -d "${output_parent}/.tracedelta-release.XXXXXX")"
cleanup() {
  rm -rf -- "${staging_dir}"
}
trap cleanup EXIT
bundle_dir="${staging_dir}/bundle"
mkdir -- "${bundle_dir}"

version_name="${version#v}"
targets=(
  linux/amd64
  linux/arm64
  darwin/amd64
  darwin/arm64
  windows/amd64
)
artifact_names=()

for target in "${targets[@]}"; do
  goos="${target%/*}"
  goarch="${target#*/}"
  extension=""
  if [[ "${goos}" == "windows" ]]; then
    extension=".exe"
  fi
  artifact_name="tracedelta_${version_name}_${goos}_${goarch}${extension}"
  artifact_names+=("${artifact_name}")
  printf 'Building %s/%s...\n' "${goos}" "${goarch}"
  (
    cd "${repo_root}"
    CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
      go build -buildvcs=false -trimpath \
        -ldflags "-X main.version=${version}" \
        -o "${bundle_dir}/${artifact_name}" ./cmd/tracedelta
  )
done

license_name="tracedelta_${version_name}_licenses.txt"
(
  cd "${repo_root}"
  go_root="$(go env GOROOT)"
  go mod vendor -o "${staging_dir}/vendor"

  printf 'TraceDelta %s license and third-party notices\n' "${version}"
  printf '\n--- TraceDelta/LICENSE ---\n'
  cat LICENSE
  printf '\n--- Go/LICENSE ---\n'
  cat "${go_root}/LICENSE"
  printf '\n--- Go/PATENTS ---\n'
  cat "${go_root}/PATENTS"

  for license_root in "${go_root}/src/vendor" "${staging_dir}/vendor"; do
    find "${license_root}" -type f \( -name 'LICENSE*' -o -name 'NOTICE*' \
      -o -name 'COPYING*' -o -name 'COPYRIGHT*' -o -name 'PATENTS*' \) -print0 \
      | LC_ALL=C sort -z \
      | while IFS= read -r -d '' license_file; do
          printf '\n--- %s ---\n' "${license_file#"${license_root}/"}"
          cat -- "${license_file}"
        done
  done
) > "${bundle_dir}/${license_name}"

checksum_name="tracedelta_${version_name}_checksums.txt"
(
  cd "${bundle_dir}"
  LC_ALL=C sha256sum "${artifact_names[@]}" "${license_name}" > "${checksum_name}"
)

mv -- "${bundle_dir}" "${output_dir}"
printf 'TraceDelta release artifacts: %s\n' "${output_dir}"
