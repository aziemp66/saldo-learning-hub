#!/usr/bin/env bash
# cover-check.sh -- enforce a coverage floor on the BEHAVIORAL layers only.
#
# `make cover` reports each module's raw total, which is dragged down by code
# that unit tests cannot (and should not) exercise: generated sqlc/proto/mock
# output, cmd/ entrypoints, config/adapter wiring, and the DB-only repository
# paths proven by `make test-integration` instead. This script recomputes each
# module's total AFTER filtering those lines out of the coverprofile, then fails
# if the behavioral coverage is under COVER_MIN.
#
# Usage: COVER_MIN=90 scripts/cover-check.sh pkg services/identity ...
set -euo pipefail

COVER_MIN="${COVER_MIN:-90}"

# Lines whose file path matches any of these are excluded from the floor. Keep
# this list in sync with the rationale in CHANGES.md.
EXCLUDE='/cmd/|/sqlcgen|/mocks/|_mock\.go|/gen/|\.pb\.go|/internal/config/|/internal/adapter/|/internal/client/|/pkg/config/|/pkg/logger/|/pkg/serve/|/pkg/grpckit/|/pgxdb/pool\.go|/pgxdb/tx\.go|/ledger_repo\.go'

fail=0
for m in "$@"; do
	prof="$m/cover-check.out"
	( cd "$m" && go test -coverprofile=cover-check.out ./... >/dev/null 2>&1 ) || {
		echo ">> cover-check: $m -- tests FAILED"; fail=1; continue; }

	# Recompute total over behavioral lines: sum covered/total statements from the
	# per-block coverprofile (format: "file:range numStmts count"), skipping the
	# "mode:" header and any excluded file.
	pct=$(awk -v exclude="$EXCLUDE" '
		NR==1 && $1 ~ /^mode:/ { next }
		{
			if ($1 ~ exclude) next
			stmts=$(NF-1); count=$NF
			total += stmts
			if (count+0 > 0) covered += stmts
		}
		END { if (total==0) print "0.0"; else printf "%.1f", covered*100/total }
	' "$prof")
	rm -f "$prof"

	status="OK"
	if awk -v p="$pct" -v min="$COVER_MIN" 'BEGIN{exit !(p+0 < min+0)}'; then
		status="BELOW ${COVER_MIN}%"; fail=1
	fi
	printf ">> cover-check: %-22s behavioral=%5s%%  [%s]\n" "$m" "$pct" "$status"
done

if [ "$fail" -ne 0 ]; then
	echo "cover-check FAILED (floor ${COVER_MIN}%)" >&2
	exit 1
fi
echo "cover-check passed (floor ${COVER_MIN}%)"
