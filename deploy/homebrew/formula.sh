#!/usr/bin/env bash
set -euo pipefail

[[ $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
args=(-e "s/@VERSION@/${1#v}/g")
for target in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  sha=$(awk -v file="t3pulse_$target.tar.gz" '$2 == file {print $1}' "$2")
  [[ $sha =~ ^[a-f0-9]{64}$ ]] || { echo "Invalid checksum for $target" >&2; exit 1; }
  args+=(-e "s/@$target@/$sha/g")
done
sed "${args[@]}" deploy/homebrew/t3pulse.rb.in
