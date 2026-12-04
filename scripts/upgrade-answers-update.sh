#!/usr/bin/env bash
# What the release being prepared changes on purpose in the API answers, applied by
# scripts/upgrade-check.sh to the answers saved from the previous release, so the comparison
# only shows what was not meant. Empty it (keep the first lines) once the release is made.
#
#   scripts/upgrade-answers-update.sh BEFORE_DIR
#
# v0.3.0: the `account` of a goal account's answer has an `owner` (null for the household's).
set -euo pipefail

before="${1:?usage: upgrade-answers-update.sh BEFORE_DIR}"

for file in "$before"/goals/*/account.json; do
	[ -f "$file" ] || continue
	jq -S '.account.owner = (.account.owner // null)' "$file" >"$file.new"
	mv "$file.new" "$file"
done
