# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 12: Deploy (2026-11-22). StoryTeller is live.

**Next:** Phase 13: Web Push notifications (PWA).

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 12 built

**The runbook is `docs/deploy.md`.** It covers the layout, deploying, the sign-up code, backups, restoring, first-time setup and a local production test.

**The user's decisions, asked at the start:**
- **Hosting:** a single server, reached over SSH, with Docker Compose, behind the host's existing Caddy.
- **Building:** images are built **on the server**, driven from the dev PC with `DOCKER_HOST=ssh://`. The dev PC's upload is slow.
- **DNS:** an `A` record for the domain, pointing at the server.
- **Backups:** a nightly `pg_dump`, plus the server's existing off-site backup job, now daily.
- **Signup:** needs a shared code (`REGISTRATION_CODE`).

**Commits, in order:**
1. `70036dd` **Production images, compose and deploy script:**
   - `adapter-static` 3 (the Kit 2 line) with `fallback: 'index.html'`;
   - `backend/Dockerfile` (a static binary on `distroless/static:nonroot`);
   - `client/Dockerfile` with `client/Caddyfile`: Caddy serves the build, passes `/api/*` to `api:3000`, gives `/_app/*` a real 404, and sets the cache headers, `Referrer-Policy: same-origin` and `nosniff`;
   - `deploy/compose.yaml`: `db`, `api` and `web`, with only `web` published, on `127.0.0.1:8080`; `api` and `web` are `read_only`, `cap_drop: ALL`;
   - `deploy/deploy.sh`;
   - `npm audit fix` (non-breaking) moved Svelte 5.19 → 5.59 and Kit 2.16 → 2.70, and `eslint.config.js` now drops one false-positive warning (`custom_element_props_identifier`) that the old `eslint-plugin-svelte` 2 raises.
2. `f1b21c2` **The sign-up code:**
   - `REGISTRATION_CODE` in the config;
   - the register handler compares the trimmed code in constant time, after the field rules and before bcrypt, and answers `403 registration_code_invalid`;
   - the signup page has a new "Sign-up code" field (`signup_code_label`/`_hint`);
   - the production compose **requires** the variable, while in development empty means open signup.
3. `44b1305` **Backups:**
   - `deploy/backup.sh`: nightly from cron, 30 days kept in `~/story-teller/backups`, written through a `.tmp` file, with an optional failure ping to `BACKUP_NOTIFY_URL`;
   - `deploy/restore-check.sh`: restores the newest dump into a scratch DB and compares every table's row count with the live one.
4. `c9c31bf` **CI**, `.github/workflows/ci.yml`, three jobs:
   - **backend:** `gofmt`, vet, build, and the tests with a Postgres service;
   - **client:** check, lint, test and build, with `PUBLIC_API_URL: ""`;
   - **docker:** both image builds.
5. `c53bc2d` **BuildKit:** `deploy.sh` requires `docker buildx` (now installed on the dev PC), and the Dockerfiles use cache mounts. Deploys went from 6.5 min to about 20 s unchanged and about 1 min for a code change.

**Tests:**
- **Go:** `TestRegisterWithCode` (missing, wrong and different-case codes, spaces trimmed, field errors first, open mode) and two config cases.
- **Client:** 75 Vitest tests (`authForms` covers the code field).

All pass with `TEST_DATABASE_URL`, along with `npm run check` and `lint`.

**Checked:**
- **Locally, with the production compose** (`-p storyteller-smoke`):
  - the cookie is `Secure; HttpOnly; SameSite=Strict`;
  - SSE through the web container, with the 25 s ping and a turn shown in Chrome **71 ms** after it was written;
  - the PDF on the read-only distroless image;
  - cold `/join` and `/read`.
- **Live:**
  - a Let's Encrypt cert, and the http→https 308;
  - the same results from inside and outside the home network;
  - signup without a code or with a wrong one gets 403, shown under the field with focus there;
  - **the user checked live updates between two devices: fast.**
- **Backups:**
  - `backup.sh` and `restore-check.sh` passed on the server;
  - a real-data drill (the dev DB: 16 stories, 77 parts) restored with identical counts;
  - the failure path leaves no `.tmp` and exits 1;
  - the off-site backup job runs daily.

## State of production

- **Users:** none yet (the friends haven't signed up). The user has the sign-up code; it's only in `~/story-teller/.env`.
- **The running version** is `c53bc2d`. To check: `ssh user@server 'docker inspect -f "{{index .Config.Labels \"org.opencontainers.image.revision\"}}" story-teller-api-1'`.
- **Host Caddy:** the site's block was added to the host's Caddyfile.
- **Disk:** 17 GB free. The BuildKit cache is about 3 GB and is pruned to a week's use on every deploy.

## Open items / manual steps

- **`/code-review`:** the user said they'd run it after this phase. It has not been run for Phases 10–12.
- **CI:** the push triggered the first run. Check that it's green in the repo's *Actions* tab (`gh` isn't installed here). If the client job fails on something environment-specific, start there.
- **A real-phone check** (iOS and Android), still not done:
  - the pinned writing box with the keyboard open;
  - the Story info sheet;
  - "Add to Home Screen" (Phase 13 needs it anyway).
- **Not clicked through on the live site:** the PDF download and the share link. Both worked locally on the same images.
- **`BACKUP_NOTIFY_URL`** is unset, so a failed nightly dump only shows in `backups/backup.log`. Set it to an ntfy topic for a ping.
- **Once there's real data,** run the drill once more: `ssh user@server '~/story-teller/backup.sh && ~/story-teller/restore-check.sh'`.

## Pitfalls found this phase

- **`adapter-static` 4 needs SvelteKit 3.** Stay on `^3` until Kit is upgraded.
- **`$env/static/public` needs `PUBLIC_API_URL` to exist.** An empty string is fine (and is what production uses); unset fails `check`, `test` and `build`. CI and the client Dockerfile set it.
- **Without buildx, `docker build` silently uses the old builder,** which ignores the cache and can't parse `--mount`. `deploy.sh` checks for it.
- **The production compose requires `REGISTRATION_CODE`,** so `docker compose` commands in `~/story-teller` fail if it's removed from `.env`. `backup.sh` uses plain `docker exec story-teller-db-1` so backups keep working anyway.
- **An env change in `.env` needs `docker compose up -d`** to recreate the container. A running container keeps its old environment: the code wasn't enforced until a redeploy.
- **The secure cookie over `http://localhost`:** browsers accept it, but curl's cookie jar drops it. Pass `-H "Cookie: jwt=…"` by hand when testing with curl.
- **zsh doesn't split `$VAR` into words.** Use arrays for curl option lists.
- **Never `docker compose down -v`** in `~/story-teller`, which deletes every story. The local smoke test always uses `-p storyteller-smoke -f deploy/compose.yaml`.

## Notes for Phase 13 (Web Push)

- **HTTPS is in place,** which push and service workers require. iOS only delivers web push to a PWA added to the home screen, so test on a real iPhone on the live site.
- **The service worker and manifest** are static files under `client/static/` (or SvelteKit's `src/service-worker.ts`). With `adapter-static` they end up in `/srv`. Check the caching in `client/Caddyfile`:
  - `/service-worker.js` must **not** be cached for a long time. Everything outside `/_app/immutable/` is already `no-cache`;
  - a manifest at the root is served by the `try_files` branch (fine);
  - a missing `/_app/*` file is a 404, which keeps a stale worker from caching HTML as JS.
- **The VAPID keys** go in `~/story-teller/.env` and must be passed through `deploy/compose.yaml` (`api.environment`, with `${VAPID_PRIVATE_KEY:?…}` like the others). Add them to `deploy/.env.example`, `backend/.env.example` and the config table in `docs/architecture.md`.
- **The API container is `read_only`:** anything the push code writes must go to the database, not to files.
- **Outgoing push requests** go from the `api` container to the push services (FCM, Mozilla, Apple). Docker's default bridge network allows that, and the distroless image has CA certificates.
- **Earlier notes still apply:**
  - edit notifications contain no text, in the user's language;
  - `notifyMembers`/`notifyUsers` are the trigger points;
  - "your turn" goes only to the next player;
  - the icons come from `client/static/favicon.svg` and the `client/tokens.js` colours (canvas `#141312`, accent `#9DB58A`);
  - there's also the `edit_withdrawn` event.
- **Deploying:** `./deploy/deploy.sh`, about 1 min.

## Known limits (not fixed)

- **Live updates:**
  - a stream outlives its login until the tab hides or reloads;
  - there are extra refetches;
  - a hidden tab's title doesn't change;
  - single server only, which production is.
- **The PDF:**
  - the date is UTC;
  - it covers Latin only (Turkish included);
  - the title and drop cap are slightly heavier than in the browser;
  - drop caps can differ from the reader for text that starts with an emoji or Greek.
- **Withdrawn requests:** after a withdraw, the member's list can show that part's previous answered request again.
- **Removing a member renumbers and recolours** the authors after them.
- **The skip guards the turn number, not the person.**
- **Re-sending the same pending edit text makes a new request ID.**
- **`/login` while logged in:** the address stays on `/login` until `/api/me` answers.
- **The sign-up code has no rate limiting** (scope rule), so it should stay long enough not to be guessed.
- **`npm audit`** still lists advisories that need major upgrades (Vite, Vitest, Kit 3). They're dev-only, or in Kit features a static build doesn't use.

## Unchanged from before

- Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`). DB tests never delete rows.
- **Handler test helpers:**
  - `newTestApp`, `newLiveApp`, and the new `testConfig()` (copy it, change a field, and build an app with `routes.NewApp`);
  - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`, `wantText`;
  - the edit helpers in `edits_test.go`;
  - `get`/`wantPDF`/`endStory`;
  - `listen`/`want`/`none`.
- **Never request an authenticated `/api/events`** through `send` or `app.Test`.
- **Every new API error code** goes in four places: the constant in `handler.go`, `docs/api.md`, `errors.ts`, and en+tr.
- **Every new string** goes in both locale files.
- **`npm run format` then `npm run lint`.**
- **Restart the local backend after Go changes.**
- **Dev test data** (users `P3_Alice`/`P3_Bob`/`P3_Cem`, password `password123`, stories 1–15) is still in the dev DB. The clean-up SQL is in the Phase 11 handoff (`git show 04bb9e7:docs/handoff.md`).
- **The password manager is disabled** in Chrome. If buttons seem dead right after signup, it's been re-enabled.
