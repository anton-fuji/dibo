#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: $0 <version-tag> <homebrew-tap-directory>" >&2
  exit 1
fi

tag="$1"
tap_dir="$2"
if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "expected a stable release tag such as v0.4.2" >&2
  exit 1
fi
version="${tag#v}"
release_url="https://github.com/anton-fuji/dibo/releases/download/${tag}"
checksums="$(curl --fail --location --silent --show-error "$release_url/checksums.txt")"

checksum_for() {
  local asset="$1" checksum
  checksum="$(awk -v asset="$asset" '$2 == asset {print $1}' <<<"$checksums")"
  if [[ ! "$checksum" =~ ^[0-9a-f]{64}$ ]]; then
    echo "missing or invalid SHA-256 checksum for $asset" >&2
    return 1
  fi
  printf '%s\n' "$checksum"
}

darwin_arm="dibo_${version}_Darwin_arm64.tar.gz"
darwin_intel="dibo_${version}_Darwin_x86_64.tar.gz"
linux_arm="dibo_${version}_Linux_arm64.tar.gz"
linux_intel="dibo_${version}_Linux_x86_64.tar.gz"
darwin_arm_sha="$(checksum_for "$darwin_arm")"
darwin_intel_sha="$(checksum_for "$darwin_intel")"
linux_arm_sha="$(checksum_for "$linux_arm")"
linux_intel_sha="$(checksum_for "$linux_intel")"

mkdir -p "$tap_dir/Formula"
cat >"$tap_dir/Formula/dibo.rb" <<FORMULA
class Dibo < Formula
  desc "A CLI tool for generating .dockerignore files from templates"
  homepage "https://github.com/anton-fuji/dibo"
  version "${version}"
  license "MIT"

  on_macos do
    on_arm do
      url "${release_url}/${darwin_arm}"
      sha256 "${darwin_arm_sha}"
    end
    on_intel do
      url "${release_url}/${darwin_intel}"
      sha256 "${darwin_intel_sha}"
    end
  end

  on_linux do
    on_arm do
      url "${release_url}/${linux_arm}"
      sha256 "${linux_arm_sha}"
    end
    on_intel do
      url "${release_url}/${linux_intel}"
      sha256 "${linux_intel_sha}"
    end
  end

  def install
    bin.install "dibo"
    generate_completions_from_executable(bin/"dibo", shell_parameter_format: :cobra, shells: [:bash, :zsh, :fish])
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/dibo --version")
  end
end
FORMULA
