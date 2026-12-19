#!/bin/sh
# Dumps the production database to ~/story-teller/backups/ and keeps 30
# days of dumps. Meant to run every night from cron on the server (see
# docs/deploy.md). Copy the backups/ folder off the server with whatever
# backup tool you use, or a dead disk takes the dumps with it.
#
# Run it by hand any time: ~/story-teller/backup.sh
set -eu

# cron starts with a bare environment: set the PATH and the folder.
PATH=/usr/local/bin:/usr/bin:/bin
cd "$(dirname "$0")"

KEEP_DAYS=30
mkdir -p backups
file="backups/storyteller-$(date +%F).dump"
tmp="$file.tmp"

# Optional: a URL to POST to when the backup fails (e.g. an ntfy.sh topic),
# read from .env without loading the rest of it. Surrounding quotes (which
# Compose allows in .env) and a Windows line ending are removed, or curl
# would get them as part of the URL and the alert would silently fail.
notify_url="$(sed -n 's/^BACKUP_NOTIFY_URL=//p' .env 2>/dev/null | tail -n 1 | tr -d '\r' |
	sed "s/^\"\(.*\)\"$/\1/; s/^'\(.*\)'$/\1/")"

fail() {
	rm -f "$tmp"
	echo "$(date -Is) backup FAILED" >&2
	if [ -n "$notify_url" ]; then
		curl -fsS -m 10 -H "Title: StoryTeller backup failed" \
			-d "The nightly database dump on $(hostname) failed. Check ~/story-teller/backups/backup.log." \
			"$notify_url" >/dev/null || true
	fi
	exit 1
}
trap fail EXIT

# Custom format (-Fc): compressed, and pg_restore can restore all of it or
# single tables. Written to .tmp first, so a dump that stops halfway never
# looks like a good one. Plain `docker exec` on the container (not
# `docker compose exec`), so a problem elsewhere in .env or compose.yaml
# can't stop the backup.
docker exec story-teller-db-1 pg_dump -U storyteller -d storyteller -Fc > "$tmp"
# An empty or tiny file means something went wrong even if pg_dump said
# it was fine.
[ "$(wc -c < "$tmp")" -gt 1000 ]
mv "$tmp" "$file"

find backups -name 'storyteller-*.dump' -mtime +"$KEEP_DAYS" -delete
# A run that was killed outright (reboot, out of memory) never reaches the
# trap, so its .tmp file would stay forever; an hour old means it's dead.
find backups -name 'storyteller-*.dump.tmp' -mmin +60 -delete

trap - EXIT
echo "$(date -Is) backup ok: $file ($(du -h "$file" | cut -f1))"
