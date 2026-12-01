#!/usr/bin/env bash
# Moves every month and date of a copy of the demo household forward (or back) by whole
# months, so that its latest movement falls in the current month and the demo always shows
# this month and the ones before it, whenever it is run. demo/ itself never changes.
#
# usage: demo-dates.sh DIR [YYYY-MM]
#
# DIR holds the copied *.csv files. The optional month stands in for the current one (the
# tests use it). A day that the new month does not have, such as the 31st, becomes its last
# day. Only a whole field that looks like YYYY-MM or YYYY-MM-DD is moved, so descriptions are
# left alone.
set -euo pipefail

dir="${1:?usage: demo-dates.sh DIR [YYYY-MM]}"
now="${2:-$(date +%Y-%m)}"
[[ "$now" =~ ^[0-9]{4}-[0-9]{2}$ ]] || {
	echo "demo-dates.sh: $now is not a month (YYYY-MM)" >&2
	exit 2
}

# The latest month of the movements is the one that becomes the current month.
latest=$(awk -F, 'FNR > 1 { m = substr($3, 1, 7); if (m > max) max = m } END { print max }' "$dir/cashflow_movements.csv")
[ -n "$latest" ] || exit 0

# Month number: year * 12 + month - 1, so that moving by months is a sum.
shift_months=$(awk -v a="$now" -v b="$latest" 'BEGIN {
	split(a, x, "-"); split(b, y, "-")
	print (x[1] * 12 + x[2]) - (y[1] * 12 + y[2])
}')
[ "$shift_months" -ne 0 ] || exit 0

for file in "$dir"/*.csv; do
	tmp="$file.shifted"
	awk -v k="$shift_months" '
	function days(y, m) {
		if (m == 2) return (y % 4 == 0 && (y % 100 != 0 || y % 400 == 0)) ? 29 : 28
		return (m == 4 || m == 6 || m == 9 || m == 11) ? 30 : 31
	}
	function moved(tok,   y, m, d, n) {
		y = substr(tok, 1, 4) + 0
		m = substr(tok, 6, 2) + 0
		n = y * 12 + (m - 1) + k
		y = int(n / 12)
		m = n % 12 + 1
		if (length(tok) == 7) return sprintf("%04d-%02d", y, m)
		d = substr(tok, 9, 2) + 0
		if (d > days(y, m)) d = days(y, m)
		return sprintf("%04d-%02d-%02d", y, m, d)
	}
	# Walks the line field by field: a date is only moved when it is a whole field.
	function line(s,   out, pre, tok, after) {
		s = "," s
		out = ""
		while (match(s, /,[0-9][0-9][0-9][0-9]-[0-9][0-9](-[0-9][0-9])?/)) {
			pre = substr(s, 1, RSTART)
			tok = substr(s, RSTART + 1, RLENGTH - 1)
			after = substr(s, RSTART + RLENGTH, 1)
			if (after == "," || after == "") tok = moved(tok)
			out = out pre tok
			s = substr(s, RSTART + RLENGTH)
		}
		return substr(out s, 2)
	}
	FNR == 1 { print; next }
	{ print line($0) }
	' "$file" >"$tmp"
	mv "$tmp" "$file"
done
