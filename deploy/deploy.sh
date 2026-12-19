#!/usr/bin/env bash
# Deploys the current commit to the server. Run it from anywhere in the
# repo:
#
#   ./deploy/deploy.sh           # refuses uncommitted changes
#   ./deploy/deploy.sh --force   # deploys the working tree as it is
#
# The images are built *on the server* (DOCKER_HOST=ssh://...): only the
# source (about 1-2 MB) is uploaded, and the server downloads the base
# images and npm packages over its own connection. See docs/deploy.md.
#
# Where to deploy comes from deploy/deploy.env (git-ignored; copy
# deploy/deploy.env.example). The same variables set in the environment
# win over the file, e.g. `DEPLOY_HOST=other ./deploy/deploy.sh`.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

env_host="${DEPLOY_HOST-}"
env_dir="${DEPLOY_DIR-}"
if [[ -f deploy/deploy.env ]]; then
	# shellcheck source=/dev/null
	source deploy/deploy.env
fi
DEPLOY_HOST="${env_host:-${DEPLOY_HOST-}}"
DEPLOY_DIR="${env_dir:-${DEPLOY_DIR-}}"
HOST="${DEPLOY_HOST:?set DEPLOY_HOST in deploy/deploy.env (see deploy/deploy.env.example)}"
DIR="${DEPLOY_DIR:-story-teller}" # on the server, relative to the home dir

# BuildKit (buildx) keeps a build cache on the server; Docker's old builder
# rebuilds everything each time and can't read the Dockerfiles' cache mounts.
if ! docker buildx version >/dev/null 2>&1; then
	echo "docker buildx is missing. Install the Docker buildx plugin (often a package named docker-buildx)." >&2
	exit 1
fi

if [[ "${1:-}" != "--force" ]] && [[ -n "$(git status --porcelain)" ]]; then
	echo "Uncommitted changes. Commit them first, or run with --force." >&2
	exit 1
fi
REV="$(git rev-parse --short HEAD)"
[[ -n "$(git status --porcelain)" ]] && REV="$REV-dirty"

echo "==> Copying compose.yaml and the backup scripts to $HOST:~/$DIR"
ssh "$HOST" "mkdir -p ~/$DIR/backups"
scp -q deploy/compose.yaml deploy/backup.sh deploy/restore-check.sh "$HOST:$DIR/"
if ! ssh "$HOST" "test -f ~/$DIR/.env"; then
	echo "~/$DIR/.env is missing on the server. See docs/deploy.md (first-time setup)." >&2
	exit 1
fi

# One build at a time, so a small server's RAM is enough.
export DOCKER_HOST="ssh://$HOST"
for image in api:backend web:client; do
	name="storyteller-${image%%:*}"
	dir="${image#*:}"
	echo "==> Building $name ($REV) on the server"
	docker build --label "org.opencontainers.image.revision=$REV" -t "$name:latest" "$dir"
done
unset DOCKER_HOST

echo "==> Starting the new version"
# Old images and week-old build cache are removed so the disk doesn't fill.
ssh "$HOST" "cd ~/$DIR && docker compose up -d && docker image prune -f >/dev/null \
	&& docker builder prune -f --filter until=168h >/dev/null && docker compose ps"
echo "==> Deployed $REV"
