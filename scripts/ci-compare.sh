#!/usr/bin/env bash
set -u

usage() {
  printf 'usage: %s TRACEDELTA_BINARY BASELINE CANDIDATE REPORT_DIRECTORY [COMPARE_OPTION VALUE ...]\n' "$0" >&2
}

if [[ "$#" -lt 4 ]]; then
  usage
  exit 2
fi

binary="$1"
baseline="$2"
candidate="$3"
report_dir="$4"
shift 4

compare_options=()
while [[ "$#" -gt 0 ]]; do
  case "$1" in
    --duration-threshold|--duration-threshold-absolute|--redact-attribute)
      if [[ "$#" -lt 2 ]]; then
        printf 'TraceDelta CI: option requires a value: %s\n' "$1" >&2
        exit 2
      fi
      compare_options+=("$1" "$2")
      shift 2
      ;;
    *)
      printf 'TraceDelta CI: unsupported compare option: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

if [[ ! -x "${binary}" ]]; then
  printf 'TraceDelta CI: binary is missing or not executable: %s\n' "${binary}" >&2
  exit 2
fi
if [[ ! -f "${baseline}" ]]; then
  printf 'TraceDelta CI: baseline artifact is missing or not a file: %s\n' "${baseline}" >&2
  exit 2
fi
if [[ ! -f "${candidate}" ]]; then
  printf 'TraceDelta CI: candidate artifact is missing or not a file: %s\n' "${candidate}" >&2
  exit 2
fi
if ! mkdir -- "${report_dir}"; then
  printf 'TraceDelta CI: report directory must be a new path with an existing parent: %s\n' "${report_dir}" >&2
  exit 2
fi

status=""
for format in json html; do
  report="${report_dir}/tracedelta-report.${format}"
  "${binary}" compare \
    --baseline "${baseline}" \
    --candidate "${candidate}" \
    "${compare_options[@]}" \
    --format "${format}" \
    --output "${report}"
  code=$?

  if [[ "${code}" -ne 0 && "${code}" -ne 1 ]]; then
    printf 'TraceDelta CI: comparison failed while producing %s (exit %d).\n' "${format}" "${code}" >&2
  elif [[ ! -s "${report}" ]]; then
    printf 'TraceDelta CI: missing or empty %s report.\n' "${format}" >&2
  elif [[ -n "${status}" && "${status}" != "${code}" ]]; then
    printf 'TraceDelta CI: report runs disagreed on the comparison result.\n' >&2
  else
    status="${code}"
    continue
  fi
  rm -f -- "${report_dir}/tracedelta-report.json" "${report_dir}/tracedelta-report.html"
  exit 2
done

printf 'TraceDelta CI: JSON report: %s/tracedelta-report.json\n' "${report_dir}"
printf 'TraceDelta CI: HTML report: %s/tracedelta-report.html\n' "${report_dir}"
if [[ "${status}" -eq 1 ]]; then
  printf 'TraceDelta CI: behavioral differences detected.\n'
else
  printf 'TraceDelta CI: no behavioral differences detected.\n'
fi
exit "${status}"
