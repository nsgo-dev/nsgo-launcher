#!/usr/bin/env bash
# Gathers the packages-<system> artifacts in the directory $1 into $2/releases, as one nsgo build of every target would leave them, and merges their nsgo-update.<system>.yaml into one manifest signed with NSGO_UPDATES_KEY.
set -euo pipefail

artifacts=${1:?usage: release-gather.sh ARTIFACTS_DIR OUTPUT_DIR}
releases=${2:?usage: release-gather.sh ARTIFACTS_DIR OUTPUT_DIR}/releases
mkdir -p "$releases"

for file in "$artifacts"/packages-*/*; do
	name=${file##*/}
	# Every system's build writes the same install scripts and long release notes.
	if [ -e "$releases/$name" ] && ! cmp -s "$file" "$releases/$name"; then
		echo "::error::The builds made different files named $name." >&2
		exit 1
	fi
	cp "$file" "$releases/$name"
done

parts=()
for system in macos linux windows; do
	parts+=("$releases/nsgo-update.$system.yaml")
done
go tool nsgo sign updates -o "$releases/nsgo-update.yaml" "${parts[@]}"
rm "${parts[@]}"
(cd "$releases" && sha256sum nsgo-update.yaml >nsgo-update.yaml.sha256)
