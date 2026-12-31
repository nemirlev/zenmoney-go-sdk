#!/usr/bin/env bash
# Exercise the release checks against published SDK revisions.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

replay() {
  local base=$1 candidate=$2 expected=${3:-}
  mkdir "$tmp/$candidate"
  git archive "refs/tags/$candidate" | tar -x -C "$tmp/$candidate"
  if bash .github/scripts/check-api.sh "$base" "$tmp/$candidate" > "$tmp/log" 2>&1; then
    if [[ -n $expected ]]; then
      echo "$candidate passed unexpectedly" >&2
      exit 1
    fi
  elif [[ -z $expected ]] || ! grep -Fq "$expected" "$tmp/log"; then
    cat "$tmp/log" >&2
    exit 1
  fi
  echo "OK $base -> $candidate"
}

replay v2.0.6 v2.0.7 'models.Company.FullTitle string'
replay v2.0.7 v3.0.0 'Expected module github.com/nemirlev/zenmoney-go-sdk/v3'
replay v2.0.7 v3.0.1
replay v3.0.1 v3.0.2 'models.Tag.StaticID string'
replay v3.0.2 v3.0.3
