#!/usr/bin/env bash
set -euo pipefail

package="${1:?package prefix required}"
bash_completion="${2:-share/bash-completion/completions/dibo.bash}"
paths=(
  "$bash_completion"
  share/zsh/site-functions/_dibo
  share/fish/vendor_completions.d/dibo.fish
)

for path in "${paths[@]}"; do
  if [[ ! -s "$package/$path" ]]; then
    echo "Missing completion script: $package/$path" >&2
    exit 1
  fi
done
