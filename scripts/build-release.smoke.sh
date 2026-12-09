#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
work_dir="$(mktemp -d "${TMPDIR:-/tmp}/tracedelta-release-smoke.XXXXXX")"
cleanup() {
  rm -rf -- "${work_dir}"
}
trap cleanup EXIT

version="v1.0.0-test"
version_name="${version#v}"
output_dir="${work_dir}/dist"
(
  cd "${work_dir}"
  "${BASH}" "${repo_root}/scripts/build-release.sh" "${version}" dist
)

expected=(
  "tracedelta_${version_name}_linux_amd64"
  "tracedelta_${version_name}_linux_arm64"
  "tracedelta_${version_name}_darwin_amd64"
  "tracedelta_${version_name}_darwin_arm64"
  "tracedelta_${version_name}_windows_amd64.exe"
  "tracedelta_${version_name}_licenses.txt"
  "tracedelta_${version_name}_checksums.txt"
)
for name in "${expected[@]}"; do
  if [[ ! -s "${output_dir}/${name}" ]]; then
    printf 'Release smoke: missing or empty artifact: %s\n' "${name}" >&2
    exit 1
  fi
done
if [[ "$(find "${output_dir}" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" -ne 7 ]]; then
  printf 'Release smoke: output contains an unexpected file count.\n' >&2
  exit 1
fi
(
  cd "${output_dir}"
  sha256sum --check "tracedelta_${version_name}_checksums.txt"
  grep -Fq -- "  tracedelta_${version_name}_licenses.txt" "tracedelta_${version_name}_checksums.txt"
  for license in TraceDelta/LICENSE Go/LICENSE github.com/modelcontextprotocol/go-sdk/LICENSE; do
    grep -Fxq -- "--- ${license} ---" "tracedelta_${version_name}_licenses.txt"
  done
)
for name in "${expected[@]:0:5}"; do
  if ! go tool nm "${output_dir}/${name}" | grep -E '[[:space:]]D[[:space:]]+main\.version$' > /dev/null; then
    printf 'Release smoke: cannot locate main.version in %s.\n' "${name}" >&2
    exit 1
  fi
  if ! grep -aFq -- "${version}" "${output_dir}/${name}"; then
    printf 'Release smoke: %s does not embed version %s.\n' "${name}" "${version}" >&2
    exit 1
  fi
done

case "$(uname -m)" in
  x86_64|amd64) native_arch="amd64" ;;
  arm64|aarch64) native_arch="arm64" ;;
  *) native_arch="" ;;
esac
case "$(uname -s)" in
  Linux*) native_binary="${output_dir}/tracedelta_${version_name}_linux_${native_arch}" ;;
  Darwin*) native_binary="${output_dir}/tracedelta_${version_name}_darwin_${native_arch}" ;;
  MINGW*|MSYS*|CYGWIN*)
    if [[ "${native_arch}" == "amd64" ]]; then
      native_binary="${output_dir}/tracedelta_${version_name}_windows_amd64.exe"
    else
      native_binary=""
    fi
    ;;
  *) native_binary="" ;;
esac
if [[ -n "${native_binary}" && ! -f "${native_binary}" ]]; then
  native_binary=""
fi
if [[ -n "${native_binary}" ]]; then
  version_output="$("${native_binary}" --version)"
  if [[ "${version_output}" != "tracedelta ${version}" ]]; then
    printf 'Release smoke: version output = %s, want tracedelta %s.\n' "${version_output}" "${version}" >&2
    exit 1
  fi
  "${native_binary}" compare \
    --baseline "${repo_root}/testdata/baseline.json" \
    --candidate "${repo_root}/testdata/baseline.json" \
    > /dev/null
fi

if "${BASH}" "${repo_root}/scripts/build-release.sh" "${version}" "${output_dir}"; then
  printf 'Release smoke: existing output directory was unexpectedly replaced.\n' >&2
  exit 1
fi
for invalid_version in "not-a-version" "v01.0.0" "v1.0.0.foo" "v1.0.0-01"; do
  if "${BASH}" "${repo_root}/scripts/build-release.sh" "${invalid_version}" "${work_dir}/invalid"; then
    printf 'Release smoke: invalid version was unexpectedly accepted: %s\n' "${invalid_version}" >&2
    exit 1
  fi
done

printf 'TraceDelta five-target release smoke passed.\n'
