#!/usr/bin/env bash
# Prints the GitHub Release body of the tag $1: how to install that version, then its notes from the file $2.
set -euo pipefail

tag=${1:?usage: release-body.sh TAG NOTES_FILE}
notes=${2:?usage: release-body.sh TAG NOTES_FILE}
base="https://github.com/${GITHUB_REPOSITORY:-nsgo-dev/nsgo-launcher}/releases/download/$tag"
file="$base/nsgo-launcher-${tag#v}"

cat "$notes"
cat <<END

## Install

macOS and Linux:

\`\`\`sh
curl -fsSL $base/install.sh | sh
\`\`\`

Windows, in PowerShell:

\`\`\`powershell
irm $base/install.ps1 | iex
\`\`\`

Or download a package:

| System | x64 | arm64 |
| --- | --- | --- |
| macOS | [.dmg]($file-macos-x64.dmg) (Intel) | [.dmg]($file-macos-arm64.dmg) (Apple silicon) |
| Windows | [setup.exe]($file-windows-x64-setup.exe) | [setup.exe]($file-windows-arm64-setup.exe) |
| Debian, Ubuntu | [.deb]($file-linux-x64.deb) | [.deb]($file-linux-arm64.deb) |
| Arch Linux | [.pkg.tar.gz]($file-linux-x64.pkg.tar.gz) | [.pkg.tar.gz]($file-linux-arm64.pkg.tar.gz) |
| Other Linux | [.AppImage]($file-linux-x64.AppImage) | [.AppImage]($file-linux-arm64.AppImage) |
END
