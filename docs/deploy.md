# Deploying

How to run StoryTeller on your own server, and how to update it, back it up and restore it. The why behind these choices is in `docs/decisions.md`.

You need:
- a Linux server with Docker and the Compose plugin, reachable over SSH;
- a domain name pointing at it;
- a reverse proxy on the server that handles HTTPS. The examples use [Caddy](https://caddyserver.com/), which gets the certificate by itself.

The examples write the domain as `stories.example.com` and the server's SSH target as `user@server`.

## How it fits together

```
browsers
      │ https
      ▼
reverse proxy on the server ── stories.example.com, HTTPS certificate
      │ http://127.0.0.1:WEB_PORT (8080 unless set)
      ▼
┌─ Docker Compose project "story-teller" (~/story-teller on the server) ─────┐
│  web  caddy:2-alpine, :8080                                                │
│   ├─ /api/*  ──────────► api  Go binary on distroless, :3000                │
│   └─ anything else ───► the static app in /srv (index.html as fallback)    │
│                          api ──► db  postgres:19-alpine, volume "pgdata"    │
└────────────────────────────────────────────────────────────────────────────┘
```

- **One origin.** The browser talks to `https://<DOMAIN>` only, and the API is under `/api`. The client is built with an empty `PUBLIC_API_URL`, so it calls relative paths. The `SameSite=Strict` login cookie, the PDF link and the live updates all rely on this.
- **Only `web` has a port**, and only on `127.0.0.1`. The database has no published port at all.
- **Live updates (SSE)** must pass through the proxies unbuffered. Caddy sends `text/event-stream` responses on at once and has no read timeout on proxied responses, and nothing compresses `/api`. The API sends a ping every 25 s. If you use another reverse proxy, turn off response buffering for `/api/events`.

**Files:**

| In the repo | What it is |
| --- | --- |
| `backend/Dockerfile` | Builds the Go API into a static binary on `distroless/static:nonroot` (migrations and fonts are embedded) |
| `client/Dockerfile` | Builds the SvelteKit app (`adapter-static`) and puts it in a `caddy:2-alpine` image |
| `client/Caddyfile` | The Caddy *inside* the web image: static files, the SPA fallback, cache headers, `/api` → `api:3000` |
| `deploy/compose.yaml` | The production stack. Copied to `~/story-teller/compose.yaml` by the deploy script |
| `deploy/.env.example` | The secrets and settings the stack needs. The real file is `~/story-teller/.env` on the server and is never committed |
| `deploy/deploy.sh` | Builds the images on the server and restarts the stack |
| `deploy/deploy.env.example` | Where `deploy.sh` deploys to. The real file is `deploy/deploy.env` and is git-ignored |
| `deploy/backup.sh` | The nightly database dump (copied to `~/story-teller/` by the deploy script) |
| `deploy/restore-check.sh` | The restore drill: restores a dump into a scratch database and compares it with the live one |

## First-time setup

1. **Tell `deploy.sh` where to deploy** (on your computer):
   ```sh
   cp deploy/deploy.env.example deploy/deploy.env
   ```
   and set `DEPLOY_HOST` to the server's SSH target. `DEPLOY_DIR` is the folder on the server, `story-teller` by default; the rest of this guide assumes the default. It only moves the folder: one server runs one copy, because the Compose project, the database volume and the image tags have fixed names. Either variable can also be set in the environment for one run (`DEPLOY_HOST=other ./deploy/deploy.sh`), which wins over the file.
2. **The folder and secrets** (on the server). The secrets are generated there and never printed:
   ```sh
   mkdir -p ~/story-teller/backups && cd ~/story-teller
   umask 077
   printf 'POSTGRES_PASSWORD=%s\nSECRET_KEY=%s\n' "$(openssl rand -hex 24)" "$(openssl rand -base64 48)" > .env
   ```
   Then add, as lines in `.env` (see `deploy/.env.example`):
   - `DOMAIN=stories.example.com`;
   - `REGISTRATION_CODE=...`, the sign-up code you'll give your friends. Compose refuses to start without it, so a public site can never have open signup by accident;
   - the push keys (see "The push keys" below);
   - optionally `WEB_PORT`, if 8080 is taken on the server.
3. **The first deploy** (from your computer): `./deploy/deploy.sh`. The app now answers on `127.0.0.1:8080` on the server only.
4. **DNS:** an `A` (and/or `AAAA`) record for the domain pointing at the server. Check it with `dig +short stories.example.com` before the next step, so the first certificate request doesn't fail.
5. **The reverse proxy.** With Caddy, add to `/etc/caddy/Caddyfile`:
   ```
   stories.example.com {
   	reverse_proxy 127.0.0.1:8080
   }
   ```
   Then:
   ```sh
   sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
   ```
   Caddy gets the certificate and redirects `http://` to `https://` by itself.
6. **Backups** (on the server; see "Backups" below):
   ```sh
   (crontab -l 2>/dev/null; echo "30 3 * * * $HOME/story-teller/backup.sh >> $HOME/story-teller/backups/backup.log 2>&1") | crontab -
   ```

## Deploying an update

From your computer, with everything committed:

```sh
./deploy/deploy.sh
```

It needs `docker buildx` on your computer, so the builds use BuildKit and its cache on the server. Typical times:
- **nothing changed:** about 20 s;
- **a code change:** about 1 min;
- **after a lockfile change, or once the week-old cache has been pruned:** a few minutes.

It:
1. copies `deploy/compose.yaml` and the backup scripts to `~/story-teller/`;
2. builds `storyteller-api` and `storyteller-web` **on the server**, one after the other. `DOCKER_HOST=ssh://<DEPLOY_HOST>` sends only the source (about 1–2 MB), and the server downloads the base images and npm packages itself, so a slow upload doesn't matter;
3. runs `docker compose up -d`, which recreates only the containers whose image changed;
4. removes old images, and build cache unused for a week.

Database migrations run by themselves when the new API starts.

- **`--force`** deploys uncommitted changes. The image is then labelled `<sha>-dirty`.
- **Which version is running:**
  ```sh
  ssh user@server 'docker inspect -f "{{index .Config.Labels \"org.opencontainers.image.revision\"}}" story-teller-api-1'
  ```
- **Rolling back:** deploy the older app with **today's** deploy files, then go back:
  ```sh
  git switch --detach <sha> && git checkout main -- deploy && ./deploy/deploy.sh --force
  git checkout HEAD -- deploy && git switch main
  ```
  Keep `deploy/` from `main`: commits before 2026-12-19 have an older `deploy.sh` that ignores `deploy/deploy.env`, and an older `compose.yaml` that always binds port 8080, whatever `WEB_PORT` says. The image is labelled `<sha>-dirty` because of the swapped files.

  A migration can't be undone this way. If the bad version changed the schema, restore a backup instead (see below).

## The sign-up code

Signing up needs the shared code (`REGISTRATION_CODE` in `~/story-teller/.env`). There's no rate limiting, so make it long enough not to guess: a few words beats four characters. To change it, edit `.env` and run `docker compose up -d` in `~/story-teller`, which recreates the API with the new value. Existing accounts are unaffected: the code is only asked for at signup.

## The push keys (VAPID)

Push notifications are signed with the server's VAPID key pair, `VAPID_PUBLIC_KEY` and `VAPID_PRIVATE_KEY` in `~/story-teller/.env`. Compose refuses to start without them. `VAPID_SUBJECT` is `https://<DOMAIN>` (set in `compose.yaml`).

- **Generating them** (once, from `backend/` in the repo): `go run ./cmd/vapid` prints both lines. Append them to the server's `.env` without echoing the private key anywhere else:
  ```sh
  go run ./cmd/vapid | ssh user@server 'cat >> ~/story-teller/.env'
  ```
  then `docker compose up -d` in `~/story-teller` (or deploy).
- **Never change them.** Every phone's subscription is tied to the public key. With a new pair, pushes to the old subscriptions fail, and each person has to turn notifications off and on again in Settings.
- **Both lines must come from the same run.** The API refuses to start with a public key that doesn't match the private one.
- **The private key is a secret**, like `SECRET_KEY`. Back it up with the rest of `~/story-teller`.

## Running it

On the server, in `~/story-teller`:

| What | Command |
| --- | --- |
| Status | `docker compose ps` |
| Logs | `docker compose logs -f api` (or `web`, `db`) |
| Restart | `docker compose restart api` |
| Stop / start | `docker compose down` / `docker compose up -d` |
| SQL shell | `docker compose exec db psql -U storyteller` |

> **⚠️ Never run `docker compose down -v` here.** `-v` deletes the `pgdata` volume, which holds every story. Plain `down` keeps it.

The containers restart by themselves after a crash or a reboot (`restart: unless-stopped`). Logs are capped at 3 × 10 MB per container.

## Backups

The stories are the whole point of the app, so back them up in two layers:

1. **Every night,** `~/story-teller/backup.sh` (from cron, see the first-time setup) dumps the database to `~/story-teller/backups/storyteller-YYYY-MM-DD.dump` and deletes dumps older than 30 days:
   - the dump is `pg_dump`'s compressed custom format;
   - it's written to a `.tmp` file first, so a dump that stops halfway never looks good;
   - each run adds a line to `backups/backup.log`;
   - if `BACKUP_NOTIFY_URL` is set in `.env` (e.g. an [ntfy.sh](https://ntfy.sh) topic), a failure also sends a message there.
2. **Off the server:** copy `~/story-teller` (the dumps and `.env`) somewhere else with the backup tool you already use (restic, borg, rsync…), after the dump has run. Without this, a dead disk takes the dumps with it.

The database volume itself is **not** backed up as files. It lives under `/var/lib/docker`, and copying a running database's files isn't safe. The dumps are what counts.

**Is it working?** The newest dump should be from today or yesterday:
```sh
ssh user@server 'ls -lt ~/story-teller/backups | head -3; tail -3 ~/story-teller/backups/backup.log'
```
A failure message can't catch cron not running at all, so look at this now and then (or after reinstalling the server).

**Restore drill.** This proves a dump can really be restored, without touching the live database:
```sh
ssh user@server '~/story-teller/backup.sh && ~/story-teller/restore-check.sh'
```
It restores the newest dump into a scratch database, compares every table's row count with the live one, prints `OK`, and drops the scratch database.

**Restoring for real** (e.g. after a bad migration or a mistake), on the server:
```sh
cd ~/story-teller
docker compose stop api      # nobody writes while restoring
docker exec -i story-teller-db-1 pg_restore -U storyteller -d storyteller --clean --if-exists --no-owner < backups/storyteller-YYYY-MM-DD.dump
docker compose start api
```
`--clean --if-exists` drops each table before restoring it, so the database ends up exactly as in the dump. Everything written after the dump is lost, so take a fresh `./backup.sh` first if the current state might still be needed.

**If the server is gone,** set up a new one (see "First-time setup"), and get `~/story-teller` back from your off-site copy. Keep the old `.env`: its `SECRET_KEY` keeps existing logins valid, and its push keys keep notifications working. Then restore the newest dump as above.

## Trying the production stack locally

The same compose file runs on your computer under its own project name, so it never touches the development database:

```sh
docker build -t storyteller-api backend && docker build -t storyteller-web client
printf 'DOMAIN=localhost\nPOSTGRES_PASSWORD=%s\nSECRET_KEY=%s\nREGISTRATION_CODE=smoke\n' "$(openssl rand -hex 24)" "$(openssl rand -base64 48)" > /tmp/smoke.env
(cd backend && go run ./cmd/vapid) >> /tmp/smoke.env
docker compose -p storyteller-smoke -f deploy/compose.yaml --env-file /tmp/smoke.env up -d
# open http://localhost:8080 (browsers treat localhost as secure, so the Secure cookie works)
docker compose -p storyteller-smoke -f deploy/compose.yaml --env-file /tmp/smoke.env down -v
```

Keep the `-p storyteller-smoke -f deploy/compose.yaml` on the `down -v`. A bare `docker compose down -v` in the repo root deletes the **development** data.
