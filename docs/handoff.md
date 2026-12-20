# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** making the repo public (2026-12-19), after Phase 13: Web Push notifications (PWA) (2026-11-22).

**Next:** the roadmap (`docs/roadmap.md`) has **no Phase 14**. Every planned phase is done. The next session is the open items below (real phones, `/code-review`, the friends signing up), or a new phase the user adds to the roadmap.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the roadmap, the roadmap wins.

## Making the repo public (2026-12-19)

- **Public on GitHub, MIT** (`LICENSE`). The history was rewritten with `git filter-repo` first: `backend/.env` is gone from every commit, and the production server's details (SSH host, addresses, backup setup, OS) were replaced in all files and commit messages. **Every commit hash changed.** The hashes below were updated; older notes in history quote the old ones (the old→new map is next to the user's local backup). The commit emails were kept. The old private repo is `storyteller-archive` on GitHub (still private, old history).
- **Never commit anything about the user's own server** (see `CLAUDE.md`). Its details live in the git-ignored `docs/private/runbook.md`; `deploy.sh` reads `DEPLOY_HOST` from the git-ignored `deploy/deploy.env`.
- **`compose.yaml` now needs `DOMAIN`** (and takes `WEB_PORT`, default 8080) from the server's `.env`. The runbook says which values the live server needs; Compose refuses to start without `DOMAIN`.
- **The README** is now for visitors; the roadmap and assumptions moved to `docs/roadmap.md`. `docs/deploy.md` is a generic self-hosting guide.

### Audit of the public repo (2026-12-20)

- **Searched:** every commit's files and messages, the author fields, the CI logs and the repo's GitHub settings, for secrets, addresses, host names, domains and private paths. Nothing about the server or any secret was found. GitHub holds only the rewritten history (one branch, no tags, pull requests or releases).
- **Reworded:** three entries in `docs/decisions.md` and two lines here still described the user's own computer and server. They're generic now.
- **Deployed** with the current `deploy.sh` afterwards, as a check that the generic deploy files still work on the live server.

## What Phase 13 built

**The user's decisions, asked at the start:**
- **The Settings switch is per device** ("Notifications on this device"). Logging out stops that device.
- **A skip, or removing the turn holder:** "your turn" for the new holder, and "turn passed to X" for the others.
- **Notifications show the story's title** (never text).

**Commits, in order:**
1. `d9b046c` **Installable app:**
   - `static/manifest.webmanifest`;
   - icons rendered from `client/icons/*.svg` by `client/scripts/make-icons.sh` (rsvg-convert, PNGs committed);
   - `src/service-worker.ts` with **no fetch handler and no caching**.

   A notification click focuses an open window and `postMessage`s the URL; the root layout calls `goto`, so drafts survive.
2. `9ebf3a4` **Subscriptions:**
   - migration `00009` (`push_subscriptions`, unique `endpoint`, `locale`);
   - `internal/db/push.go`;
   - `VAPID_PUBLIC_KEY`/`VAPID_PRIVATE_KEY`/`VAPID_SUBJECT` (all empty = push off);
   - `go run ./cmd/vapid`;
   - `GET /api/push/key`, `POST /api/push/subscribe`, `POST /api/push/unsubscribe`;
   - the codes `push_unavailable`, `invalid_subscription`.
3. `f77d6fc` **Sending:**
   - `internal/push` (webpush-go v1.4.0): `Notify` in a goroutine, TTL 3 days, Topic `turn-<id>`/`edit-<id>`, 2 KB records, 404/410 deletes the row;
   - the who-gets-what rules in `handlers/pushes.go`;
   - `db.RemoveMember` now returns `heldTurn`;
   - `POST /api/push/test`.
4. `425720a` **Client:**
   - `/settings` (from the account menu) with the new `ui/Switch`;
   - `src/lib/push.ts` (enable/disable/sync/forget);
   - `src/lib/pushNotification.ts`, which words each push from Paraglide `push_*` messages in the payload's `locale`;
   - notes for iOS-not-installed, blocked permission, no server keys, and **Brave**;
   - client-only codes `push_subscribe_failed`, `push_brave_disabled`.

The full who-gets-what table is in `docs/api.md` ("What a push carries"). The design is in `docs/architecture.md` ("Push notifications", backend and client) and `docs/decisions.md`.

**Tests:**
- **Go:**
  - config VAPID cases;
  - the subscription endpoints;
  - `pushes_test.go`: a `pushRecorder` checks every recipient for writes, skips, removals, edits, finishing and blind stories;
  - `internal/push`: a fake push service over TLS. The test **decrypts the messages as a browser would** and checks the VAPID JWT's `sub`;
  - `heldTurn` in the db tests.
- **Client:** 111 Vitest tests (`Switch`, `push`, `pushNotification`, the settings page).

All pass with `TEST_DATABASE_URL`, along with `-race` on `push` and `handlers`, `npm run check` and `lint`.

**Checked by hand, locally (Brave, real FCM):**
- the Settings page at 390 px and on desktop, in Turkish;
- the test notification;
- Bob writing a turn → "Kuyudaki Ses: Yazma sırası sende." for Alice with the app closed;
- the user clicked it → the open tab moved to the story **without a reload**.

**Checked live:** migration 00009 applied, push keys loaded, and the manifest served as `application/manifest+json`. `/service-worker.js` is `no-cache`.

## State of production

- **The running version** is the audit's commit from 2026-12-20 (the app's code is unchanged since Phase 13). Check with `ssh user@server 'docker inspect -f "{{index .Config.Labels \"org.opencontainers.image.revision\"}}" story-teller-api-1'`.
- **The VAPID keys** were generated this session and appended to `~/story-teller/.env` (the private key was never printed). **Never change them:** a new pair silently breaks every subscription. `VAPID_SUBJECT` is fixed in `deploy/compose.yaml` (`https://${DOMAIN}`).
- **Users:** none yet. Push hasn't been tried on the live site.

## Open items / manual steps

- **Try it on real phones** on the live site. This is the real test of the phase:
  - **iPhone:** Safari → Share → Add to Home Screen → open from the home screen → account menu → Settings → turn on → "Send a test notification";
  - **Android:** Chrome, same steps; installing is optional there;
  - **fully close and reopen the app, and check the switch is still on** (see the pitfall about a lost subscription);
  - then a real turn between two accounts;
  - the Phase 12 phone checks are still open too: the pinned writing box with the keyboard open, and the Story info sheet.
- **`/code-review`:** run for Phase 12 (fixed in `27f334b`) and for Phase 13 (fixed in the commit after the handoff; three findings were kept as known limits below). Phases 10–11 (the UI work) haven't had one.
- **CI:** every commit is pushed. Check the last run with `gh run list -L 3`.
- **Brave users** must turn on `brave://settings/privacy` → "Use Google services for push messaging" and restart Brave. The app now says so.
- **Earlier open items:**
  - `BACKUP_NOTIFY_URL` is unset;
  - rerun the restore drill once there's real data: `ssh user@server '~/story-teller/backup.sh && ~/story-teller/restore-check.sh'`;
  - click the PDF and share link on the live site.
- **Dev DB leftovers from the test:**
  - story 17 "Kuyudaki Ses" (P3_Bob, P3_Alice);
  - one `push_subscriptions` row for P3_Alice (harmless: the dev backend has no keys).
- **The dev backend on :3000 is still the old binary** (the auto-mode check blocked restarting it). Restart it before using it: `cd backend && go run ./cmd/main.go`.

## Pitfalls found this phase

- **Brave doesn't reach Google's push service by default.** `pushManager.subscribe` fails with `AbortError: Registration failed - push service error`. Chrome/Edge/Android use FCM; Firefox and Safari use their own.
- **The browser lost its subscription once, cause not confirmed.** Right after the first successful subscribe (the server had the row), a fresh tab found no subscription in Brave, so the switch showed off; turning it on again worked. It happened around a Brave restart, but nothing proves the restart caused it. Watch for it on the phones (see the open items).
- **webpush-go v1.4.0:**
  - it adds `mailto:` to any subject that isn't `https:` (`push.subscriber` strips ours);
  - it pads every message to 4096 bytes by default (we use 2048);
  - it ignores `VapidExpiration` (tokens are always 12 h).
- **Paraglide works in the service worker** as long as every message gets `{ locale }`; then it never touches `localStorage`. The built worker was run in Node to prove it.
- **`Notification.requestPermission()` must be the first await** in `enablePush` (Safari's user-gesture rule). A test pins it.
- **Testing locally with push:** keep `backend/.env` untouched by passing the keys as env vars (godotenv doesn't override them). For example, a second backend on `PORT=3001` with a client started with `PUBLIC_API_URL=http://localhost:3001`. Chrome-family browsers allow push on `localhost`.
- **The Phase 12 pitfalls still apply:**
  - adapter-static stays on `^3`;
  - `PUBLIC_API_URL` must exist (empty is fine);
  - an `.env` change needs `docker compose up -d`;
  - curl drops the Secure cookie on `http://localhost`;
  - zsh doesn't split `$VAR`.

  They're in `git show 27f334b:docs/handoff.md`. The dev-data clean-up SQL is in `git show c7ec0cc:docs/handoff.md`.
- **A variable named `state` in a Svelte component** clashes with the `$state` rune's type-checking. Use another name.

## Known limits (not fixed)

- **Push:**
  - a notification lost to a server crash between the commit and the send isn't retried;
  - turn and edit notifications for one story replace each other only within their kind;
  - there's no per-kind opt-out (all or nothing per device);
  - **from the Phase 13 code review, kept for later:**
    - **endpoint takeover:** someone who learned another user's push endpoint could post it with their own keys, and the row would move to them until the owner's next page load re-claims it. Endpoints are effectively secret capability URLs. The fix would be to move a row only when its keys match (`SavePushSubscription`);
    - **recipients from a later state:** `pushTurnMoved` reloads the story after the commit. If the next player writes within that moment, the first action's notifications use the later state (someone can get two "your turn"s and someone none). The fix would be to return the new holder from `db.AddContribution`/`SkipTurn`/`RemoveMember` inside the transaction;
    - **an expired login leaves the old row:** when a session expires instead of logging out (or `onUnauthenticated` fires), `forgetPush` doesn't run. If another user then logs in, `syncPush` cancels the browser side but can't delete the first user's row, so their next notification is lost as "gone" (410) before the row is removed.
  - **a browser that loses its subscription goes off silently**: the switch shows off, and nothing tells the user. If this happens on phones, the fix is for `syncPush` to re-subscribe when the device's owner matches and permission is still granted (not built).
- **Live updates:**
  - a stream outlives its login until the tab hides or reloads;
  - there are extra refetches;
  - a hidden tab's title doesn't change;
  - single server only.
- **The PDF:**
  - the date is UTC;
  - it covers Latin only (Turkish included);
  - the title and drop cap are slightly heavier than in the browser.
- **Withdrawn requests:** the member's list can show that part's previous answered request again.
- **Removing a member renumbers and recolours** the authors after them.
- **The skip guards the turn number, not the person.**
- **The sign-up code has no rate limiting** (scope rule).
- **`npm audit`:** advisories that need major upgrades (Vite, Vitest, Kit 3) remain.

## Unchanged from before

- Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`). DB tests never delete rows.
- **Handler test helpers:**
  - `newTestApp`, `newLiveApp`, and the new `newPushApp` (returns a `pushRecorder`), plus `pushConfig(t)` (an app with VAPID keys) and `testConfig()`. `routes.NewApp` now takes `(cfg, hub, pusher)`;
  - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`;
  - the edit helpers;
  - `listen`/`want`/`none`.
- **Never request an authenticated `/api/events`** through `send` or `app.Test`.
- **Every new API error code** goes in four places: `handler.go`, `docs/api.md`, `errors.ts`, and en+tr.
- **Every new string** goes in both locale files.
- **`npm run format` then `npm run lint`.**
- **Deploying:** `./deploy/deploy.sh`, about 1 min. Never `docker compose down -v` in `~/story-teller`.
- **Dev test data:** users `P3_Alice`/`P3_Bob`/`P3_Cem`, password `password123`.
