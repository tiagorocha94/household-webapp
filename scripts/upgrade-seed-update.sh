#!/usr/bin/env bash
# The update to the seed files that the release being prepared asks for in its changelog, applied by
# scripts/upgrade-check.sh to the previous release's files before the new server starts (a person
# does the same by hand when upgrading). Empty it (keep the first lines) once the release is made.
#
#   scripts/upgrade-seed-update.sh SEED_DIR
#
# v0.3.0: goal_accounts.csv gets an `owner` column after `name`, goal_account_movements.csv a
# `movement` column at the end; both stay empty.
set -euo pipefail

seed="${1:?usage: upgrade-seed-update.sh SEED_DIR}"

# Plain comma-separated fields (no quotes), as the demo files are. Files that already have the
# column (an older release to upgrade from, on demand) are left as they are.
if [ -f "$seed/goal_accounts.csv" ] && ! head -n 1 "$seed/goal_accounts.csv" | grep -q "owner"; then
	awk -F, 'BEGIN { OFS = "," } NR == 1 { $1 = $1 FS "owner" } NR > 1 { $1 = $1 FS "" } { print }' \
		"$seed/goal_accounts.csv" >"$seed/goal_accounts.csv.new"
	mv "$seed/goal_accounts.csv.new" "$seed/goal_accounts.csv"
fi
if [ -f "$seed/goal_account_movements.csv" ] && ! head -n 1 "$seed/goal_account_movements.csv" | grep -q "movement"; then
	awk -F, 'BEGIN { OFS = "," } NR == 1 { print $0 ",movement"; next } { print $0 "," }' \
		"$seed/goal_account_movements.csv" >"$seed/goal_account_movements.csv.new"
	mv "$seed/goal_account_movements.csv.new" "$seed/goal_account_movements.csv"
fi
