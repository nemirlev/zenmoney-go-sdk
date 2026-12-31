#!/usr/bin/env bash
# Run from the repository root with full history. Optional arguments support
# replaying a previous release against a specific baseline and source tree.
set -euo pipefail
export LC_ALL=C GOWORK=off
base=${1:-$(git tag --merged HEAD --sort=-v:refname | sed -nE '/^v[0-9]+\.[0-9]+\.[0-9]+$/p' | sed -n '1p')}
candidate=${2:-.}
version=$(jq -er '.["."] | strings' "$candidate/.release-please-manifest.json")
stable='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
if [[ ! ${base#v} =~ $stable || ! $version =~ $stable ]]; then
  echo "Expected a stable baseline tag and manifest version, got '$base' and '$version'" >&2
  exit 1
fi

IFS=. read -r major minor patch <<< "$version"
IFS=. read -r old_major old_minor old_patch <<< "${base#v}"
if (( major < old_major || (major == old_major && (minor < old_minor || (minor == old_minor && patch < old_patch))) )); then
  echo "Manifest v$version is behind $base" >&2
  exit 1
fi

module=$(cd "$candidate" && go list -m -f '{{.Path}}')
expected="github.com/nemirlev/zenmoney-go-sdk/v$major"
echo "Checking $module at v$version against $base"
if [[ $module != "$expected" ]]; then
  echo "Expected module $expected for v$version" >&2
  exit 1
fi
if (( major != old_major )); then
  echo "New major version with matching module path"
  exit 0
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/base"
git archive "refs/tags/$base" | tar -x -C "$tmp/base"
go build -o "$tmp/api" .github/scripts/api.go
snapshot() {
  (cd "$1" && go list -deps -export -json=ImportPath,Name,Export,DepOnly ./...) |
    "$tmp/api" | sort
}
snapshot "$tmp/base" > "$tmp/before"
snapshot "$candidate" > "$tmp/after"
comm -23 "$tmp/before" "$tmp/after" > "$tmp/removed"
if [[ -s "$tmp/removed" ]]; then
  echo "Removed or changed public declarations since $base. A major release is required." >&2
  cat "$tmp/removed" >&2
  exit 1
fi
# Feature PRs keep the previous manifest. Check the proposed version once
# Release Please bumps it, when we know whether this is a patch or a minor.
if (( minor == old_minor && patch > old_patch )) && ! cmp -s "$tmp/before" "$tmp/after"; then
  echo "Public additions require a minor release, not v$version" >&2
  comm -13 "$tmp/before" "$tmp/after" >&2
  exit 1
fi
