#!/bin/sh
# Restore drill: proves that a backup can really be restored, without
# touching the live database. It restores a dump into a scratch database
# (restore_check), compares the row count of every table with the live
# database, and drops the scratch database again. See docs/deploy.md.
#
#   ~/story-teller/restore-check.sh                  # the newest dump
#   ~/story-teller/restore-check.sh backups/x.dump   # a specific one
#
# Rows written between the dump and the check make the counts differ, so
# run it right after ./backup.sh, or expect small differences.
set -eu
cd "$(dirname "$0")"

dump="${1:-$(ls -t backups/storyteller-*.dump | head -n 1)}"
db() { docker exec -i story-teller-db-1 "$@"; }

# "table=rows table=rows ..." for every table in the public schema.
counts() {
	db psql -U storyteller -d "$1" -tA -c "
		SELECT string_agg(format('%s=%s', table_name,
			(xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM %I', table_name), false, true, '')))[1]),
			' ' ORDER BY table_name)
		FROM information_schema.tables WHERE table_schema = 'public'"
}

echo "Restoring $dump into restore_check"
db dropdb -U storyteller --if-exists restore_check
db createdb -U storyteller restore_check
trap 'db dropdb -U storyteller restore_check' EXIT
db pg_restore -U storyteller -d restore_check --no-owner < "$dump"

live="$(counts storyteller)"
restored="$(counts restore_check)"
echo "live:     $live"
echo "restored: $restored"
if [ "$live" = "$restored" ]; then
	echo "OK: the backup restores and every table has the same number of rows."
else
	echo "DIFFERENT: see the counts above." >&2
	exit 1
fi
