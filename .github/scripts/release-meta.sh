#!/usr/bin/env bash
# Checks that the checked-out commit is ready to release as the tag $1 (vX.Y.Z or vX.Y.Z-name.N) and writes its notes, the CHANGELOG.md section of that version, to the file $2. Prints version= and build= lines for a workflow's outputs. Run it before pushing a tag: the release workflow runs the same checks, but only once the tag is public.
set -euo pipefail

tag=${1:?usage: release-meta.sh TAG NOTES_FILE}
notes=${2:?usage: release-meta.sh TAG NOTES_FILE}
cd "$(dirname "$0")/../.."

fail() {
	echo "::error::$1" >&2
	exit 1
}

number='(0|[1-9][0-9]*)'
part='(0|[1-9][0-9]?)'
[[ $tag =~ ^v$number\.$part\.$part(-[a-z]+\.([1-9][0-9]?))?$ ]] || fail "$tag is not vX.Y.Z or vX.Y.Z-name.N with Y, Z and N at most 99."
version=${tag#v}
# Updates install only over a lower build number, so a release's is above those of its prereleases, which count from 1 to 98.
last=${BASH_REMATCH[5]:-99}
[ -z "${BASH_REMATCH[4]}" ] || [ "$last" -le 98 ] || fail "$tag: a prerelease number is at most 98."
build=$((BASH_REMATCH[1] * 1000000 + BASH_REMATCH[2] * 10000 + BASH_REMATCH[3] * 100 + last))

configured=$(awk '$1 == "version:" { print $2; exit }' nsgo.yaml)
[ "$configured" = "$version" ] || fail "nsgo.yaml has version $configured, not $version."

left=$(find changelog.d -maxdepth 1 -type f -name '*.md' ! -name README.md | sort | tr '\n' ' ')
[ -z "$left" ] || fail "Changelog fragments not yet moved into CHANGELOG.md: $left"

awk -v heading="## [$version]" '
	index($0, heading) == 1 { found = 1; next }
	found && /^## / { exit }
	found { print }
' CHANGELOG.md >"$notes"
grep -q '[^[:space:]]' "$notes" || fail "CHANGELOG.md has no notes for $version."

echo "version=$version"
echo "build=$build"
