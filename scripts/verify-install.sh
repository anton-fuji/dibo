#!/usr/bin/env bash
set -euo pipefail

binary="${1:?path to dibo binary required}"
version="${2:?expected version required}"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
output="$tmp_dir/.dockerignore"
output_arg="$output"
if [[ "${RUNNER_OS:-}" == Windows ]]; then
  output_arg="$(cygpath -w "$output")"
fi

[[ "$("$binary" --version | tr -d '\r')" == "dibo $version" ]]
"$binary" init Go --output "$output_arg"
grep -qi '^### Go ###' "$output"
