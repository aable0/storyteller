# Architecture

How StoryTeller fits together. This document describes the **current** state of the code. Planned parts are marked *(planned)*. Update this file whenever the structure, data model, or request flow changes.

## Overview

```
 Browser                      Go backend (Fiber, :3000)            PostgreSQL
┌──────────────────┐  fetch  ┌──────────────────────────┐  pgx   ┌──────────┐
│ SvelteKit client │ ──────► │ routes → handlers → db   │ ─────► │  users   │
│ (Vite, :5173)    │ ◄────── │                          │ ◄───── │  ...     │
└──────────────────┘  JSON + └──────────────────────────┘        └──────────┘
                      jwt cookie
```

- The **client** is a SvelteKit app. In development it runs on `http://localhost:5173` and calls the backend directly with `fetch(..., { credentials: 'include' })` so the browser sends the auth cookie.
- The **backend** is a JSON API built with Go Fiber. CORS allows the dev client origin with credentials. It also streams live updates (Server-Sent Events, `GET /api/events`) to open tabs, which then refetch through the JSON API.
- The **database** is PostgreSQL, accessed with a `pgxpool` connection pool held in the global `db.DB`.

### In production

In production all of this sits behind one origin (the site's domain), on a single server. Docker Compose runs three containers:
- **`web`**: Caddy serving the static client build, and passing `/api/*` to the API;
- **`api`**: the Go binary;
- **`db`**: PostgreSQL.

The host's own Caddy terminates HTTPS in front of them. Because the client and API share the origin, the client calls relative `/api/...` paths and CORS isn't involved. The full picture, with the deploy and backup steps, is in `docs/deploy.md`.

## Backend

| Package              | Responsibility                                                       |
| -------------------- | -------------------------------------------------------------------- |
| `cmd`                | `main.go`: load config, connect DB (with a ping), apply migrations, build the app with `routes.NewApp`, one `live.NewHub()` and one `push.New(cfg, nil)`, listen. On SIGINT/SIGTERM it shuts down gracefully: `app.ShutdownWithTimeout(5s)`, then `pusher.Wait()` so notifications already on their way are sent. `vapid/main.go`: `go run ./cmd/vapid` prints a new Web Push key pair for `.env` |
| `config`             | `Load()` reads `.env` (optional) and validates all settings into a `Config` struct at startup (see below) |
| `internal/db`        | Connection pool, migrations (`Migrate`, `migrations/*.sql`) and SQL queries: users (`db.go`: `CreateUser`, `GetUserByUsername`, `GetUserByID`; lookups return `ErrUserNotFound`) and stories (`stories.go`: `CreateStory`, `ListStoriesForUser`, `GetStoryForMember`, `JoinByInvite`, `AddContribution`, `EndStory`, each returning sentinel errors such as `ErrStoryNotFound` or `ErrNotYourTurn`) |
| `internal/handlers`  | HTTP handlers (`Register`, `Login`, `Logout`, `Me`; stories in `stories.go`, with their input rules and the invite-token generator in `story_validate.go`), the app-wide `ErrorHandler` (`errors.go`), password/JWT helpers (`auth.go`), signup validation (`validate.go`), the `RequireAuth` middleware (`middleware.go`), and the shared error response helper, error codes and auth cookie builder (`handler.go`). `handlers.New(cfg, hub, pusher)` returns a `*Handler` holding the config, the live-update hub and the push sender (a `Pusher`). `events.go` has the `Events` stream handler and the `notifyMembers` / `notifyUsers` helpers. `push.go` has the push endpoints (`PushKey`, `SubscribePush`, `UnsubscribePush`) and the subscription checks (an endpoint must be at one of the `pushServices` hosts); `pushes.go` decides who gets which push notification, and has `TestPush` |
| `internal/push`      | Web Push sending (see "Push notifications" below): `Service` (`New(cfg, httpClient)`, `Notify`, `NotifyNow`, `Wait`), the notification kinds, `Message`, `Payload` and `Topic`. Uses [webpush-go](https://github.com/SherClockHolmes/webpush-go) for the VAPID token and the RFC 8291 encryption. Its test runs a fake push service over TLS and decrypts the messages as a browser would |
| `internal/live`      | Live updates (Server-Sent Events). A `Hub` keeps, per user ID, the channels of that user's open streams (one per browser tab): `Subscribe(userID)` opens one, `Publish(event, userIDs...)` passes an `Event{StoryID, Kind}` to every open stream of those users without ever blocking (a full 16-event buffer drops the event), and `Serve(w, userID)` writes one stream in the SSE format until the client goes away. It knows nothing about stories or HTTP; the handlers decide who hears what (see "Live updates" below) |
| `internal/pdf`       | The book PDF (`pdf.Write(w, pdf.Book)`, with [gopdf](https://github.com/signintech/gopdf)). `layout.go` places every line on A5 pages without drawing anything (title, byline, date, ornaments, word wrap, the drop cap and the lines it indents, page breaks, page numbers), measuring through a function so the tests can pass a fake one; `book.go` loads the fonts, drops characters they can't draw (`keepDrawable`) and draws the result. The fonts, Newsreader's static "16pt" cut in Regular and SemiBold (the app's story font), are embedded from `fonts/` (`//go:embed`, OFL licence in `fonts/OFL.txt`), so the server needs no installed fonts. `capHeight` in `layout.go` must match the font (a test reads it from the file). A text that doesn't start with a letter or digit gets no drop cap (`splitDropCap`, the same rule as the reader's `hasDropCap`). Used by `handlers/pdf.go` (`StoryPDF`, `SharedStoryPDF`) |
| `internal/testdb`    | Test helper: connects to `TEST_DATABASE_URL` and migrates, or skips the test if it isn't set |
| `routes`             | `NewApp(cfg, hub, pusher)` builds the whole Fiber app: the error handler, `recover` and CORS middleware, then `Setup(app, cfg, hub, pusher)`, which maps URLs to handlers and decides which ones sit behind `RequireAuth`. `main.go` and the handler tests both use `NewApp`, so the tests run the same wiring as the server |

### Errors

Handlers send their own errors with `errorResponse` (`{"success": false, "code", "message"}`, codes listed in `docs/api.md`). Anything that slips past them reaches `handlers.ErrorHandler`, set in `fiber.Config` by `NewApp`:
- no route for the path → 404 `not_found`; the path exists for another method → 405 `method_not_allowed`; a body over the 4 MB limit → 413 `body_too_large`; any other request error Fiber raises itself keeps its 4xx status with `bad_request`;
- any other returned error, or a panic (turned into an error by the `recover` middleware) → logged with method and path, answered with 500 `internal_error`.

So the client always receives JSON with a code, and a bug in one handler can't take the server down.

### Live updates

An open dashboard or story page keeps a Server-Sent Events stream open (`GET /api/events`, see `docs/api.md`):

1. `RequireAuth` checks the login as for any request. The `Events` handler reads the user ID, sets the SSE headers and hands the connection to `hub.Serve` through fasthttp's `SetBodyStreamWriter`. That writer runs in its own goroutine **after** the handler has returned, so it can't use the `fiber.Ctx`, and Fiber's `recover` middleware doesn't cover it: `Serve` recovers (and logs) its own panics.
2. `Serve` subscribes, writes `retry: 5000` and `: connected` at once (so the headers go out and the browser fires `open`), then writes each event as `data: {"storyId":…,"kind":…}` and a `: ping` comment every 25 s. Every write is flushed; a failed write means the client left, and `Serve` unsubscribes and returns. So a closed tab is noticed at the next write, within 25 s.
3. After an action has been **committed**, its handler publishes: `notifyMembers(ctx, storyID, kind, extra...)` sends to every current member (`db.MemberIDs`) plus any extra user (the member just removed); `notifyUsers` sends to the given users only (edit requests and rejections: the host and the requester). A failure to load the member list is only logged, because the action has already happened and the tabs still catch up on their next poll.
4. The client refetches through the normal endpoints, so an event never needs to carry text and blind mode is still decided only in `loadStory`.

The hub is in memory, so events only reach streams connected to the same server process (see `docs/decisions.md`). `fiber.New` sets no read, write or idle timeout, which the long-lived streams rely on.

### Push notifications

Phones (and closed tabs) hear about turns through Web Push, sent next to the live updates:

1. **Who gets what** is decided in `handlers/pushes.go`, right after the `notifyMembers`/`notifyUsers` call, once the change is committed:
   - `pushTurnMoved` (a write, a skip, or removing the turn holder; `db.RemoveMember` returns `heldTurn`) reloads the story as the actor sees it. `CurrentTurn()` gives the new holder, who gets `your_turn`. Everyone else gets `turn_written` (name = writer) or `turn_passed` (name = the new holder);
   - `pushFinished`: `story_finished` to every member but the host;
   - a member's edit request: `edit_requested` (name = requester) to the host;
   - `pushEditDecided`: `edit_approved`/`edit_rejected` to the requester.

   **The actor never gets one about their own action.** Joins, withdrawn and dropped requests, and the host's own edits send nothing. A failed reload is only logged.
2. **`push.Service.Notify(userIDs, Message)`** (`internal/push`) returns at once and sends in a goroutine with its own 30 s context (the request's ends with the handler):
   - it reads the users' `push_subscriptions` and, per browser, encrypts `Payload(msg, sub.Locale)`, the JSON `{kind, storyId, title, name, locale}`, with webpush-go;
   - each message is padded to a 2 KB record, with TTL 3 days, `Topic` `turn-<id>` or `edit-<id>` (a newer one replaces an undelivered older one), and Urgency `high` for `your_turn`;
   - a 404/410 answer deletes the subscription; other failures are logged with the push service's host name only.
   - `NotifyNow` is the same, but waits and returns the counts (used by `POST /api/push/test`), and `Wait()` lets tests wait for the background sends.
3. **The service worker** (`client/src/service-worker.ts`) turns the payload into the notification's text in the subscription's language (see the client's push section).

`push.Message` has no field for story text, so a notification can't carry a blind story's hidden parts: only the title and a username. The `Handler` holds a `Pusher` interface (`Notify`, `NotifyNow`), threaded through `routes.NewApp(cfg, hub, pusher)`; the handler tests pass a `pushRecorder` that records `(userID, Message)` pairs. Without VAPID keys the service does nothing.

### Configuration

Settings come from environment variables. In development they're read from `backend/.env` (copy `backend/.env.example`). In production they're set directly, and a missing `.env` file is fine. `config.FromEnv()` checks everything at startup and reports **all** problems at once. Any problem stops the server with exit code 1.

| Variable       | Required | Default | Rule |
| -------------- | -------- | ------- | ---- |
| `POSTGRES_URL` | yes      |         | Postgres connection string |
| `SECRET_KEY`   | yes      |         | JWT signing key, at least 32 characters |
| `PRODUCTION`   | no       | `true`  | `true`/`false`. When `true`, cookies are `Secure` (HTTPS only). Unset means production, so forgetting it is the safe mistake |
| `PORT`         | no       | `3000`  | 1–65535 |
| `CORS_ORIGINS` | yes      |         | Comma-separated exact origins, e.g. `http://localhost:5173`. `*` is rejected because the API uses credentialed (cookie) requests |
| `REGISTRATION_CODE` | no  | empty   | The friends' shared sign-up code. When set, `POST /api/register` needs it in `code`; empty means anyone can sign up. Surrounding spaces are trimmed |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` | no | empty | The Web Push key pair, base64url (P-256: 65 and 32 bytes). Generate it with `go run ./cmd/vapid`, once per server. All three VAPID variables empty means push is off (`cfg.PushEnabled()`); setting only some of them is an error, and so is a public key that doesn't belong to the private one (checked with `crypto/ecdh` at startup, since a mismatch would make every push service refuse every message). **The private key is a secret** |
| `VAPID_SUBJECT` | no      | empty   | How push services can reach the owner: `https://…` or `mailto:…` |

### Authentication flow

1. `POST /api/register` or `POST /api/login` with JSON credentials.
2. On register, the input is validated first (`validateRegister`), so bad requests never pay for bcrypt. Then the password is hashed with bcrypt (cost 12) and the user is inserted. On login, an unknown username and a wrong password get the same 401 `invalid_credentials`. For an unknown user a dummy bcrypt check still runs, so the response time doesn't give it away either.
3. The backend signs a JWT (HS256, `SECRET_KEY`) whose only claims are `sub` (user ID), `iat` and `exp` (30 days).
4. The JWT is set as the `jwt` cookie: `HttpOnly`, `SameSite=Strict`, `Path=/`, `Secure` unless `PRODUCTION=false`, expiring with the token. `Handler.authCookie` builds it, so setting and clearing it use identical attributes.
5. On protected routes, `RequireAuth` (`internal/handlers/middleware.go`) runs before the handler:
   - it reads the cookie, verifies it with `ParseToken` (HS256 only, `exp` required, numeric `sub`), and loads the user with `db.GetUserByID`;
   - any failure is a 401 `unauthenticated`;
   - on success it stores the `db.User` in `c.Locals("user")`, and the handler reads it with `currentUser(c)`.

   Loading the user on every request costs one indexed query, but a deleted account is locked out immediately and the username/email are never stale.
6. `GET /api/me` returns that user. `POST /api/logout` overwrites the cookie with an expired, empty one.

## Data model

The schema is defined by SQL migrations in `backend/internal/db/migrations/` (managed with [goose](https://github.com/pressly/goose)). The files are embedded into the binary, and **the backend applies pending migrations on startup** (`db.Migrate`, called from `main.go`). goose records applied versions in the `goose_db_version` table. A Postgres advisory lock stops two processes from migrating at the same time.

To change the schema, add a new numbered file (e.g. `00002_create_stories.sql`) with `-- +goose Up` and `-- +goose Down` sections. Never edit a migration that has already been applied.

| Table   | Columns |
| ------- | ------- |
| `users` | `id` (identity PK), `username`, `email`, `password_hash` (bcrypt), `created_at`. Unique indexes `users_username_lower_key` on `lower(username)` and `users_email_lower_key` on `lower(email)` (migration `00002`) |

Usernames keep the case they were typed with, but uniqueness and login ignore it. `db.CreateUser` lets the unique indexes reject duplicates and maps the PostgreSQL error (code `23505`, by index name) to `ErrUsernameTaken` / `ErrEmailTaken`. There's no "does it exist?" query first, which would race with a simultaneous signup.

| Table           | Columns |
| --------------- | ------- |
| `stories`       | `id`, `host_id` → users, `title`, `limit_type` (`word` / `sentence` / `chars`), `limit_chars` (10–2000, set only for `chars`), `status` (`active` / `finished`), `turn_position` (whose turn it is, as a member position), `invite_token` (unique), `share_token` (unique, NULL until a member shares the finished story; a CHECK allows it only on finished stories; migration `00004`), `visibility` (`full` / `blind`, set at creation and never changed) and `blind_window` (1–10, set only for `blind`; migration `00007`), `created_at`, `finished_at` (set iff finished). Migration `00003` |
| `story_members` | PK `(story_id, user_id)`, `position` (1 = host, then join order; unique per story; **gaps** once someone is removed), `joined_at`. Only **current** members have a row |
| `story_blocks`  | PK `(story_id, user_id)`, `blocked_at`. Members the host removed **and blocked**; the invite link refuses them. Migration `00006` |
| `contributions` | `id`, `story_id`, `author_id` → users, `text`, `turn_number` (1, 2, 3… per story; **unique per story**: `contributions_story_turn_key`), `skipped` (migration `00005`), `created_at`, `edited_at` (NULL until an edit changes the text; migration `00008`). A **skipped turn** is a row with `skipped = true`, `text` NULL (CHECK `contributions_skipped_text_check`) and `author_id` = the member whose turn it was |
| `edit_requests` | `id`, `contribution_id` → contributions (cascade), `requester_id` → users, `proposed_text`, `status` (`pending` / `approved` / `rejected` / `dropped`), `created_at`, `decided_at` (set iff not pending). At most **one pending request per contribution** (partial unique index `edit_requests_one_pending_key`). Migration `00008` |
| `push_subscriptions` | `id`, `user_id` → users (**cascade**: it isn't story data), `endpoint` (unique: one row per browser), `p256dh`, `auth` (the browser's keys), `locale` (`en`/`tr`, checked in Go so a new language needs no migration), `created_at`, `updated_at`. Saving an endpoint that exists moves it to the new user. Migration `00009`, functions in `internal/db/push.go` |

Rules the database enforces with named `CHECK` constraints: the limit type, status and visibility values, `limit_chars` being set only (and always) for `chars`, `blind_window` being set only (and always) for `blind`, and `finished_at` being set exactly when the story is finished.

**Removing a member** deletes their `story_members` row (`db.RemoveMember`, host only, active stories only, never the host). So every membership check (`memberPosition`, `GetStoryForMember`, the `ListStoriesForUser` join) treats them as a stranger without any extra filter, and their contributions keep their name because `contributions.author_id` points at `users`. With "block" a `story_blocks` row is added too, and `JoinByInvite` answers `ErrJoinBlocked`; without it they can join again like anyone (at `MAX(position) + 1`). If they held the turn, `advanceTurn` passes it on from their old position. The byline (`Story.Authors`, built by `bylineAuthors` in `loadStory`) is the current members plus removed users who wrote a turn.

**Edits** (`internal/db/edits.go`). Nothing is ever deleted from a story; an edit replaces a contribution's text in place and sets `edited_at`.
- `db.EditContribution`: under the row lock it checks membership, that the story is active, that the turn is a **written** contribution the user can **see** (blind mode), and that they wrote it. The host's edit applies at once. Anyone else's becomes a pending `edit_requests` row. A pending request for the same contribution is **deleted and re-inserted** (not updated), so the new text gets a new ID and a host answering from a stale page gets `ErrEditRequestNotFound` instead of approving text they never saw.
- `db.DecideEditRequest` (host only): approve copies `proposed_text` into the contribution; reject leaves it. Either way the request gets its status and `decided_at`.
- `db.WithdrawEditRequest` (the requester only, pending requests only): deletes the request, as a replacement would. It returns the host's ID for the `edit_withdrawn` event.
- **Clean-up**, each in the transaction of the action that causes it: `AddContribution` marks pending requests on parts that just left the blind window `dropped`; `EndStory` marks all pending requests `dropped`; `RemoveMember` **deletes** the removed member's pending requests (so `dropped` only ever means "the part is now hidden" to someone who rejoins).
- **Reading:** while a story is active, `loadStory` loads the **latest request per contribution** into `Story.EditRequests` (tagged `json:"-"`; the handler picks what each viewer gets). Finished stories load none.

**Deleting:** deleting a story deletes its members, contributions and blocks (`ON DELETE CASCADE`). References to `users` have no cascade, so deleting a user who hosts, joined or wrote in a story fails. Story text is never lost by accident; delete the user's stories first if you really mean it.

### Turns

- **Whose turn** is stored on the story (`turn_position`), not computed from the contribution count. Positions **can have gaps** (1, 3, 4), so no code assumes they run 1..n.
- **Passing the turn** (`advanceTurn`): the turn goes to the lowest member position above the current one, or, past the end of the order, to the lowest position of all. Invariant: `turn_position` always points at a current member. The host can never leave, so a story always has one.
- **Writing a turn** (`db.AddContribution`) saves the text with `turn_number = last + 1` and then calls `advanceTurn`.
- **Skipping** (`db.SkipTurn`, host only): inserts a skip row for the current turn number and calls `advanceTurn`. It takes the turn number like a write does, so a stale or doubled skip gets `ErrTurnTaken`. Skip rows count for `MAX(turn_number)` but are filtered out (`NOT skipped`) wherever text is read, so they never appear in the API. Blind mode must filter them the same way.
- **Joining** (`db.JoinByInvite`) appends the new member at position `MAX(position) + 1` (not the member count + 1, which may already be taken when there are gaps) and leaves `turn_position` alone. So whoever's turn it was keeps it, and the newcomer writes after the current last member (see `docs/decisions.md`).
- **Serializing writes:** every write to a story (contribute, skip, remove, join, end) runs in a transaction that starts with `SELECT … FROM stories WHERE id = $1 FOR UPDATE` (`lockStory`). Writes to the same story therefore happen one at a time, and a join can't interleave with a turn.
- **Stale or doubled submissions:** the client sends the turn number it's writing for. If it's not the current one, the write fails with `ErrTurnTaken`, which catches a double submit (two tabs, or a host who is alone in a story and so always has the turn). The unique `(story_id, turn_number)` rule is the backstop and is mapped to the same error by constraint name.
- **Sharing:** `db.ShareStory` locks the story like the other writes, checks membership and that it's finished, and sets `share_token` only if it's still NULL. Otherwise it returns the existing token, so sharing is idempotent. `db.GetSharedStory` loads a finished story by that token, for anyone.
- **Reading:** `db.GetStoryForMember` (and `GetSharedStory`, through the same `loadStory` helper) reads the story, members and contributions in one read-only `REPEATABLE READ` transaction, so the queries see the same moment. The next turn number (`MAX(turn_number) + 1`) is loaded in the same transaction into `Story.NextTurn`. `Story.CurrentTurn()` derives `{number, userId}` from it and `turn_position` (nil once finished).
- **Blind mode** (`applyBlindWindow`, the last step of `loadStory`): in an active `blind` story it cuts `Story.Contributions` down to the last `blind_window` written turns and sets `Story.HiddenCount`. It runs **after** `NextTurn` (all rows, skips included) and the byline (every written turn), so neither depends on what's visible. Every story response (member pages, the host's actions, the share link) goes through `loadStory`, so this is the only place that decides what's hidden, and hidden text never leaves the `db` package. A later feature that reads contribution text some other way (events, notifications) must apply the same rule.
  - The rule itself is one function, `blindHiddenCount` ("of N written turns, how many are hidden, oldest first"). `applyBlindWindow` uses it for what members see, and the edit functions use it under the row lock (`hiddenTurns`), so "visible" means the same thing in both.
  - **Edit request text:** right after `applyBlindWindow`, `hideRequestText` clears `ProposedText` on every request whose turn isn't among the visible contributions. That matters even for decided requests: an approved request's text *is* the contribution's text. Pending requests on hidden parts shouldn't exist (they're dropped when the part leaves the window), so this is the second guard.

### Local database

`docker-compose.yml` at the repo root runs PostgreSQL for development only (production uses `deploy/compose.yaml`, see `docs/deploy.md`) (port `127.0.0.1:5432`, user/password/db `storyteller`). `docker/postgres/init.sql` also creates `storyteller_test`, which the tests use.

## Client

The client is a single-page app: `src/routes/+layout.ts` sets `ssr = false`, so pages render only in the browser (see `docs/decisions.md`).

| Route        | State                                                          |
| ------------ | -------------------------------------------------------------- |
| `/`          | 🔒 Dashboard: "Start a story" and your **active** stories, the ones where it's your turn first, each with a "Your turn" badge or "Waiting for …". Below it, a link to the library with the number of finished stories. Separate empty states for "no stories at all" and "nothing in progress" |
| `/stories/new` | 🔒 Create a story: title, contribution limit and visibility mode (**Full**, the default, or **Blind** with a number of visible parts, 1–10, default 3). A note says the mode can't be changed later |
| `/stories/[id]` | 🔒 The story page. **Top:** where the story stands ("It's your turn · turn 7", "Waiting for bob to write turn 6.", or finished, with a link to the library), the ¹² "Show who wrote what" toggle (`ui/ToggleButton`), a "Story info" button (phones only), the host's "N edit requests are waiting →" notice, and the title. **The text** as prose (`StoryText`, `max-w-prose`), with the newest part underlined in sage; in a blind story a note and "… N earlier parts are hidden" (`hiddenCount`; the API only sends the visible parts). **The writing box** (`WriteTurn.svelte`, only for the member whose turn it is) is pinned to the bottom of the screen: its label carries the limit ("Write turn 7 · one sentence"), the text box is `TurnTextField.svelte` (serif, live limit check with the server's rules, a counter, Enter sends in a sentence story and Ctrl/Cmd+Enter elsewhere), and the button stays disabled until there is text that fits. **Story info** (`StoryInfo.svelte` inside `ui/Sheet`: a bottom sheet on phones, a sticky panel from `lg`) has the story's rules, `EditRequests.svelte` (the host's pending requests, each shown as one text with the changes marked word by word by `lib/wordDiff.ts`, with Approve / Reject; other members see their own requests' statuses, with Withdraw on pending ones), `Members.svelte` (the turn order, numbered by place in the list since positions can have gaps; the host gets Remove, an `InlineConfirm` with the rejoin/block choice), "Edit my parts", the invite link (`CopyLink`), and the host's tools: `SkipTurn.svelte` (names the person; its question closes by itself if the turn moves on) and `EndStory.svelte`. Host tools only exist while the story is active. **Edit my parts** swaps the text for `EditParts.svelte`: a sticky "Done editing" bar (focus moves there), then every visible part, your own with an Edit button that opens a prefilled box (your pending proposal if you have one). Each part keeps its own half-typed text, so switching parts loses nothing. The writing box is hidden meanwhile (the draft stays in the page). Edited parts are marked "(edited)" here only |
| `/join/[token]` | 🔒 The invite link. Joins the story when it opens (in an `$effect` on the token, not in `load`, because SvelteKit may run `load` early when a link is hovered; an effect, unlike `onMount`, also reruns if the page is reused for another invite link), then replaces itself with the story page. While it joins it shows `Loading`; a failure shows `PageError` ("Couldn't join the story", with Try again when the server couldn't be reached). Logged-out visitors go through login or signup and come back here via `redirectTo` |
| `/library`   | 🔒 Library: your finished stories (from the layout's story list), most recently finished first, as cards linking to the reader: title, byline, opening line, finished date and part count (all from the list's finished-only fields) |
| `/library/[id]` | 🔒 The reader: the story as a book page (`StoryReader.svelte`). Above the book, in one row: "← Back to the library", the ¹² toggle, **Download PDF** (a plain link to `GET /api/stories/:id/pdf` with `data-sveltekit-reload`; the server's `Content-Disposition: attachment` makes it a download, and the auth cookie goes along because `localhost:5173` and `:3000` are the same site) and **Share it**, which opens a panel under the row: a "Create a public link" button, or, once the story is shared, the `/read/<token>` link with Copy (`CopyLink.svelte`, also used for the invite link). A story that's still active redirects to `/stories/[id]` (in `load`) |
| `/read/[token]` | **Public**, no login: a shared story in the same book page, with a slim header (app name, a Dashboard link if you're logged in, from a `loadSession` that nothing waits for, and the language switcher). It lives outside both route groups, so no login check runs; the token in the URL is the permission. Its Download PDF link goes to `GET /api/shared/:token/pdf` |
| `/settings`  | 🔒 Settings, reached from the account menu. For now one setting: the **"Notifications on this device"** `Switch`, with what you'll hear about. Depending on the browser (`pushSupport()`): a note that it can't do push; on an iPhone or iPad outside the installed app, how to "Add to Home Screen"; a warning when the browser blocks notifications (switch disabled); a note when the server has no push keys (`push_unavailable`, switch disabled). When on, **"Send a test notification"** (`POST /api/push/test`) says whether it went out |
| `/login`     | Login form. Empty fields are flagged under the field. A wrong username or password shows as a `Notice` and clears the password. On success it stores the user and goes to `?redirectTo` (or `/`) |
| `/signup`    | Signup form with the same field rules as the server, plus a "repeat password" check, with the username and password rules shown as hints. On success the user is logged in and redirected like login |

**Phones:** Most turns are expected to be written on a phone, so the pages are checked at about 390 px. The header stays one row (45 px; checked in Turkish with a two-digit count). On the story page the writing box is pinned to the bottom of the screen (`sticky`, so it sits after the story's last line once you scroll there), and the turn order, edit requests, invite and host tools are in the "Story info" sheet, which becomes a side panel from `lg`.

**The design system's components** are in `src/components/ui/`. `docs/ui-guide.md` says which one to use when.

| Component | What it is |
| --- | --- |
| `Button` | Variants `primary`, `secondary`, `danger`, `danger-outline` (opens a question about something that can't be undone) and `ghost`. A link when given `href`. At least 44 px tall. `busy` disables it and sets `aria-busy`. `element` is bindable, for moving focus back to it. |
| `TextField`, `TextArea`, `Select` | Wrapped in `Field`: label, hint or error (`role="alert"`, plus `aria-invalid` and `aria-describedby` on the control) and an optional counter. Other attributes go on to the control. `TextArea serif` and `TextField serif` use the story font. Their class lists are in `styles.ts`, each setting every property once. |
| `InlineConfirm` | The two-step confirmation: a button that opens a question with Cancel, then "Yes". Focus moves to the question and back to the button. Escape cancels. `open` is bindable, and the page decides when it closes. |
| `Sheet` | Extra content beside a page ("Story info"). Below `lg` a modal bottom sheet (focus moves in, Tab stays inside, Escape/Close/the dimmed page close it and focus goes back to the opener, the page doesn't scroll); from `lg` a sticky side panel. One copy in the page, hidden with CSS when closed, never unmounted, so the controls inside keep in-flight requests. An Escape already handled inside (an open `InlineConfirm`) doesn't close it. The breakpoint comes from Svelte's `MediaQuery`; `vitest-setup.ts` stubs `matchMedia`, so tests run as a phone. |
| `RadioGroup` | A fieldset of 44 px radio rows, each named by its label and described by its own description; `extra` renders a field under an option (always, so nothing moves). Generic over the value (`string` or `boolean`). |
| `ToggleButton` | An on/off button with `aria-pressed` (the ¹² toggle). |
| `Switch` | A setting that takes effect at once ("Notifications on this device"): a full-width `role="switch"` row with the label, a track and knob (the knob's side says on/off without colour), and an optional description (`aria-describedby`). The parent owns `checked`: `onchange(next)` asks, and the parent sets it once it has happened; `busy` while it does. |
| `PageError` | A page whose data couldn't load: heading, the error, "Try again" when the server couldn't be reached, and a way back. |
| `Notice` | Tones `error` (role alert), `warning`/`success` (role status) and `info`, with an optional `action`. |
| `Badge`, `Panel`, `EmptyState`, `Loading` | Small building blocks. |

**Component tests:** Vitest with Testing Library (`npm test`) runs in jsdom. The tests are `*.test.ts` files next to the components; `src/vitest-setup.ts` adds the DOM matchers, and `ui/test-helpers.ts` has `text()` for passing text as a snippet. Story page components are tested with a mocked `api` (`vi.mock('$lib/api', async (original) => ({ ...(await original()), api }))`, keeping the module's other exports for the session) and the story in `stories/[id]/testStory.ts`. A component whose prop is bound by its parent (WriteTurn's `draft`) is tested through a small `*.test.svelte` harness that binds it. The Vitest settings are in `vite.config.ts` (the `svelteTesting()` plugin makes Svelte build components for the browser).

Shared components in `src/components/`:
- `StoryText.svelte`: a story's text as prose (one `<p>` of spans, `whitespace-pre-wrap` on each span, hovering shows the author). With "Show who wrote what" on (`showAuthors`, off by default everywhere), each part is in its author's colour and starts with the author's number as a superscript; `AuthorLegend.svelte` above the text explains them (swatch, number, name). Numbers and colours come from `src/lib/authorColours.ts`: an author's number is their place in the story's `authors` (the byline, keyed by username since the public story has no IDs), and the colour is `palette[(n - 1) % 8]`, from one of two fixed palettes (light shades for the `dark` variant, dark shades for `paper`), written out as full Tailwind class names. A `dark` variant for the story page, which highlights the newest part, and a `paper` one for the reader. `showEdited` (story page only) marks edited parts: in the hover title, and with colours on also as a small visible "(edited)".
- `StoryReader.svelte`: the book page. Its controls (an optional back link, the ¹² toggle, Download PDF, and the page's `actions` snippet) are in a row above the card, and a `panel` snippet goes under that row. A cream card with a serif title, a byline built from the story's `authors` (members plus removed members who wrote a turn) with `Intl.ListFormat` ("alice, bob and cem" / "alice, bob ve cem"), the finished date (`Intl.DateTimeFormat`), the text with a drop cap (`first-letter:` on the paragraph, since `::first-letter` doesn't work on inline spans; left out while author colours are on, because the first character is then the first author's number, and when the text doesn't start with a letter or digit after any punctuation: `hasDropCap` in `lib/stories.ts`, the same rule as the PDF) and "The End". It takes a minimal story shape, so it can also show a public story, and a `pdfUrl` for its Download PDF link.

🔒 Pages in the `src/routes/(app)/` route group need a login. `/login` and `/signup` live in `src/routes/(auth)/`, whose layout sends an already logged-in user on to `?redirectTo` (or `/`). Folder names in parentheses don't appear in the URL.

The `(auth)` layout shows:
- the language menu at the top right;
- the app's name and a one-line description;
- when `redirectTo` is an invite (`/join/…`), a note that you need an account to join the story you were invited to.

The form starts at a fixed height, so an error appearing doesn't make it jump.

**Login and signup check their fields themselves** (`novalidate`, with the rules in `src/lib/authForms.ts`: `checkLogin`, `checkSignup`), so problems show under each field in the app's language rather than in the browser's bubbles:
- The rules are the server's (`validate.go`), and the error codes are the API's (`invalid_username`, `password_too_short`…), plus the client-only `field_required` and `passwords_dont_match`. A message reads the same whichever side caught it.
- `signupErrorField` puts a server error such as `username_taken` under its field.
- Focus goes to the first field with a problem.

Unit tests are in `authForms.test.ts`.

### Installing the app (PWA)

The app can be added to a phone's home screen and then opens without the browser's bars.
- **`static/manifest.webmanifest`:** the name, `display: standalone`, the canvas colour and the icons. Linked from `src/app.html`, along with iOS's own `apple-touch-icon` and `apple-mobile-web-app-title`.
- **The icons:** `static/icons/*.png`, rendered from the SVGs in `client/icons/` by `scripts/make-icons.sh` (run by hand, needs `rsvg-convert`; the PNGs are committed). They are:
  - `icon.svg` (192 and 512 px, and the 180 px `apple-touch-icon`): `favicon.svg`'s book on a full-bleed square;
  - `maskable.svg`: the same book shrunk into the safe zone, for Android's shaped icons;
  - `badge.svg`: a white silhouette for Android's status bar.
- **`src/service-worker.ts`:** SvelteKit builds it to `/service-worker.js` and registers it on every page. It **caches nothing and has no `fetch` handler** (see `docs/decisions.md`). It takes over at once (`skipWaiting` + `clients.claim`), and it handles notification clicks:
  - a window already on the notification's page is focused;
  - otherwise an open window is focused and sent `{type: 'navigate', url}`, and the root `+layout.svelte` calls `goto(url)`, so half-typed text survives;
  - with no window, a new one opens.
- **Caching:** Caddy serves `/service-worker.js` and the manifest with `no-cache` (everything outside `/_app/immutable/`), and its MIME table types `.webmanifest` as `application/manifest+json`.

### Push notifications (client)

Turning notifications on and off for this device lives in `src/lib/push.ts`; the server side is under "Push notifications" in the backend section.
- **`pushSupport()`:** `ready`, `unsupported`, or `needs-install` for an iPhone/iPad outside the installed app (iOS only allows push there; iPadOS is spotted as a "Mac" with a touch screen).
- **`enablePush(userId)`:**
  1. `Notification.requestPermission()`, **called before anything is awaited**, so Safari still counts it as the click (a test pins this);
  2. `GET /api/push/key`;
  3. `pushManager.subscribe({ userVisibleOnly: true, applicationServerKey })` on the worker's registration (replacing a subscription made with an old key);
  4. `POST /api/push/subscribe` with the subscription and `getLocale()`;
  5. it records the user ID in `localStorage` (`storyteller-push-owner`).

  If the browser refuses to subscribe, the code is `push_subscribe_failed`, or `push_brave_disabled` in **Brave** (`navigator.brave`). Brave only reaches Google's push service once "Use Google services for push messaging" is on in `brave://settings/privacy`; until then every subscribe fails with `AbortError: Registration failed - push service error`.
- **`disablePush()`** and **`forgetPush()`** (called by the `(app)` layout before logging out, while the cookie still works) tell the server and cancel the browser's subscription. They never fail, because a cancelled subscription's endpoint is dead anyway and the server drops it on its next try.
- **`syncPush(userId)`:** run once per load by the `(app)` layout. It re-sends the subscription, so the server has the current language (switching languages reloads the page) and keys. If the device's subscription was turned on by **another user**, it's cancelled instead, so a shared device never shows someone else's notifications.
- **The service worker** shows what arrives: `buildNotification` (`src/lib/pushNotification.ts`, tested on its own) words it with the Paraglide messages (`push_*`) in the payload's `locale`, which works in the worker because a message function given `{ locale }` never reads `localStorage`. It uses the story's title as the notification title, the 192 px icon and the monochrome badge, `tag` `turn-<id>`/`edit-<id>` with `renotify`, and `data.url`: the story, the library page for `story_finished`, Settings for the test. An unknown or broken message still shows a general one (iOS stops delivering to sites whose pushes show nothing).

### Session and route protection

- `src/lib/session.svelte.ts` holds `session` (`{ user, loaded }`, a `$state` object). `loadSession(fetch)` fills it from `GET /api/me` once; `setUser(user)` is called after login/signup and `logout()` calls `POST /api/logout`. Components read `session.user` and update automatically.
- `src/routes/(app)/+layout.ts` runs before any protected page: it awaits `loadSession` and, if there's no user, redirects to `/login?redirectTo=<the page they wanted>`. If `/api/me` failed with `network_error` / `internal_error` (kept in `session.errorCode`), nobody knows whether you're logged in, so it throws `error(503)` with the code as the message instead of showing a login form that couldn't work either.
- `src/routes/+error.svelte` is the error page for anything that can't load at all: an unknown address (404) or that 503. It has its own one-row header (brand, language), since it may show when nobody's login is known. It shows a heading ("Page not found" / "Something went wrong"), the translated message (`errorMessage(page.error.message)`, or a 404 text of its own), a **Try again** button (a full reload, which asks `/api/me` again; not on 404s) and a link to the start page.
- `src/routes/+layout.svelte` shows a thin progress bar at the top while `navigating.to` is set (from `$app/state`). It fades in after 150 ms so quick page changes don't flicker, and it doesn't slide with `prefers-reduced-motion`. Auto-refresh isn't a navigation, so it never shows the bar.
- `src/routes/(app)/+layout.svelte` is the **app shell** around every logged-in page:
  - a **"Skip to content"** link, the first thing Tab reaches;
  - a one-row header with the brand, the main navigation (Dashboard `/`, Library `/library`; the current one has `aria-current="page"` and a sage underline) with the waiting count as a `Badge`, and the **account button** (your initial);
  - the page in a centered `<main id="main">`, with the stale `Notice` on top when needed.

  The account button is `src/components/AccountMenu.svelte`, a disclosure (a button with `aria-expanded`, not an ARIA menu, since it holds a select). It opens a panel with "Signed in as …", the language switcher and **Log out**, and closes on Escape (focus back to the button), a click outside, or navigation. Moving these out of the header row is what keeps it to one row on a phone. There's no profile page: profiles are postponed (README, "Later").
- **Lost logins:** when any API call other than `/api/me` answers `unauthenticated` (the login expired or the cookie is gone while a page is open), `api()` calls the handler registered with `onUnauthenticated`. `session.svelte.ts` registers one that clears `session.user` and goes to `loginUrl(…)`, so the user logs in and comes straight back. If the 401 came while loading the *next* page (a link was clicked), it uses that page (`navigating.to` from `$app/state`), not the one still in the address bar. The handler is registered rather than imported, because `session.svelte.ts` already imports `api.ts`.
- Pages that fetch data have a `+page.ts` `load` that first does `await parent()`, so it runs after the login guard and a logged-out visitor is only redirected once.
- **The story list is loaded by the layout:** after the login guard, `(app)/+layout.ts` also fetches `GET /api/stories` and returns `{ stories, storiesErrorCode }`. Layout data is merged into every page's `data`, so the header (count of stories waiting for you, a blue pill on the Dashboard link), the dashboard and the library all use the same list without fetching it again. The load reads `url.pathname` on every run on purpose: SvelteKit reruns a load only when something it read changes, so this makes the list rerun on every navigation (e.g. right after creating or joining a story). `waitingFor(stories, userId)` in `src/lib/stories.ts` picks the active stories whose `turnHolder` is you. Each entry also has its members, part count and last activity (for the dashboard's rows) and, once finished, its byline and opening line (for the library's cards). `ListStoriesForUser` gets these with three queries for the whole list (the stories with their counts, then every member, then each finished story's first part per author for `bylineAuthors`), not one query per story. An active story's entry carries no text at all, so it can't leak blind-mode parts.
- `src/lib/redirect.ts`: `safeRedirect(target)` only allows paths on this site (blocks open redirects such as `?redirectTo=//evil.example`); `loginUrl(path)` builds the login link.

### Live updates and auto-refresh

**The live stream:** `liveUpdates()` from `src/lib/liveUpdates.svelte.ts`, called once by the `(app)` layout, opens one `EventSource` to `GET /api/events` (with credentials) per tab, **only while the tab is visible**: hiding the tab closes it, showing it opens a new one. A hidden tab therefore holds no connection (browsers allow about 6 per server over HTTP/1.1, and each stream keeps one busy) and its title doesn't change in the background (chosen with the user). The browser reconnects a dropped stream by itself, every 5 s as the server asks; if it gives up for good (a `401`, or an answer that isn't a stream), the module tries again after 30 s. Leaving the `(app)` group (logging out) closes it. Listeners register with `onLiveUpdate(fn)` and are called on every event **and on every (re)connection**, since events sent while the stream was down are lost.

**Refreshing:** `autoRefresh(paused)` from `src/lib/autoRefresh.svelte.ts`, called by the dashboard and the story page, reruns the page's loads (`invalidateAll()`):
- as soon as a live update arrives, for **any** of your stories (so the story page's "waiting" count in the header stays current too). If the page is busy (`paused()`) or a refresh is already running (it may have fetched just before the change), the update is remembered (`wanted`) and the refresh runs as soon as that's over;
- every 20 s while the tab is visible, never in a hidden tab (the fallback in case an update is missed);
- at once when you come back to the tab (`visibilitychange`), and the 20 s count restarts then;
- never while `paused()` is true. The story page pauses while a turn, a skip, a removal, an edit or an answer to an edit request is being sent (the bindable `busy` props of `WriteTurn`, `SkipTurn`, `Members`, `EditParts` and `EditRequests`), while "End story" is being sent, and during a manual Refresh.

`invalidateAll()` doesn't recreate the page component, so local state survives a refresh: the "who wrote what" toggle, the "Edit my parts" mode with an open edit box and its text (kept in `EditParts`, so it only closes if its part disappears), and your half-written turn. The turn's text is kept in the page as a `TurnDraft` (`{ storyId, turn, text }`, bound to `WriteTurn`), so it also survives the writing box closing when the host skips your turn, and is back when your turn comes round. The draft remembers the turn it was started for: if the turn number moved on under it (skipped, and back to you before you sent), the first Send is refused on the client with `turn_moved` ("Not sent: your turn was skipped…"), and the next Send goes to the current turn. Without this, the text would land on a turn whose newer parts you never saw, past the server's `turn_taken` guard, since it carries the current turn number.

**Going to another story** (e.g. Back from `/stories/12` to `/stories/11`) is different: SvelteKit reuses the same page component, so the page resets what belongs to one story (an `$effect.pre` on `story.id` closes "End story" and "Edit my parts" and clears the busy flags), and wraps its body in `{#key story.id}`, so `Members`, `SkipTurn`, `EditParts`, `EditRequests` and `WriteTurn` start fresh. Without that, an open "Yes, end it" or "Remove Bob?" panel would carry over to the next story. A refresh keeps the same ID, so none of this happens on a refresh. The story page's `refresh()` resets its `refreshing` flag in a `finally`, because that flag holds back auto-refresh.

**Failed refreshes:** `(app)/+layout.ts` and `stories/[id]/+page.ts` keep the last data that loaded (per user, and per story ID) in a module variable. If a later load fails with `network_error` or `internal_error` (`isTransientError` in `api.ts`), they return that data with `storiesStale` / `stale: true` instead of an error, and the `(app)` layout shows a "may be out of date" note above the page, with a Try again button (the pages also retry by themselves). The next successful refresh clears it.

**Tab title:** the story page's title starts with "✍ Your turn ·" when it's your turn, and the dashboard's with "(N)" when N stories are waiting for you.

### Design system

The app has one look, dark only, described in `docs/decisions.md` ("Night"). The rules for building UI with it are in `docs/ui-guide.md`.

- **Tokens:** the colours are in `client/tokens.js`, a plain JS file read by two things:
  - `tailwind.config.ts` turns them into classes (`bg-canvas`, `bg-raised`, `text-ink`, `text-muted`, `border-field`, `text-accent`, `text-danger`, `text-warning`, `text-author-1…8`…), next to the type sizes (`text-meta`, `text-story`, `text-title`), radii (`rounded-control`, `rounded-sheet`) and `shadow-float`;
  - `scripts/check-contrast.js` (run by `npm run lint`) checks every combination the UI uses against WCAG AA: 4.5:1 for text, 3:1 for control edges and the focus ring. That includes the author colours on every background and the reader's paper palette, read from `authorColours.ts`. A colour change that breaks readability fails the lint.
- **Tailwind's own palette** (`stone-500`, `amber-50`…) is only used by the reader's light paper page; the contrast script checks those pairs too. Every other page uses the tokens.
- **Fonts:** Inter (interface) and Newsreader (stories, titles, the boxes you write in) are self-hosted from the `@fontsource-variable/*` npm packages, imported in the root `+layout.svelte` and bundled by Vite. They replace Tailwind's `font-sans` and `font-serif`. Each font is split by character range, so a page downloads the latin-ext file (Turkish ğ, ş, İ, ı…) only when it shows those letters.
- **Base styles** (`app.css`):
  - `color-scheme: dark`, so native controls and scrollbars are dark;
  - the body's colours and font;
  - one `:focus-visible` outline (2 px sage) for the whole app.

### Translations (i18n)

- UI text lives in `client/messages/en.json` and `tr.json` (same keys in both; `npm run lint` checks this). Paraglide compiles them into `src/lib/paraglide/` (generated, git-ignored), and components call them as functions: `import { m } from '$lib/paraglide/messages'` then `{m.login_title()}`, or `m.shell_signed_in_as({ username })` for messages with parameters.
- **Plurals** ("1 story" / "2 stories") use Paraglide variants: the message is a list with `declarations` (`input count`, `local countPlural = count: plural`), `selectors` and a `match` per plural category (`countPlural=one`, `countPlural=*` for the rest), and it compiles to `Intl.PluralRules`. Turkish doesn't pluralise after a number, so its two variants are usually the same text. `scripts/check-messages.js` checks each variant text, too.
- Settings are in `client/project.inlang/` (`settings.json`: locales; `paraglide.config.js`: output folder and detection strategy).
- The language is chosen in the browser: the saved choice (`localStorage` key `PARAGLIDE_LOCALE`), else the browser language, else English. `setLocale()` saves it and reloads the page. Paraglide also saves the *detected* language on the first visit, so after that the browser language is no longer consulted on that device until localStorage is cleared or the switcher is used. `getLocale()` returns the current one; the root `+layout.svelte` copies it into `<html lang>`.
- `src/components/LanguageSwitcher.svelte` is a `Select` of the languages, each named in its own language ("English", "Türkçe"). Its label shows in the account menu (`showLabel`) and is for screen readers only elsewhere. It's in the account menu, on the error page and, through `src/routes/(auth)/+layout.svelte`, on the login and signup pages, so the language can be changed before logging in.
- The generated code is rebuilt by the Vite plugin (`npm run dev` / `build`) and by `npm run i18n`, which `npm run check` runs first.

### Talking to the API

- `api<T>(path, { method, body, fetch })` in `src/lib/api.ts` sends JSON with `credentials: 'include'` (so the cookie travels cross-origin in development) and never throws: it returns `{ ok: true, data }` or `{ ok: false, code, status }`. An unreachable backend gives the code `network_error`.
- `errorMessage(code)` in `src/lib/errors.ts` is the one place that turns error codes into text, in the current language (each code maps to an `error_*` message). Forms keep the error *code* in state and look up the text when rendering it.
- `apiUrl(path)` builds the URL. The base comes from `PUBLIC_API_URL` in `client/.env` (copy `client/.env.example`). It's read through `$env/static/public`, so it's baked in at build time, and `npm run check` fails if it's missing. The production build sets it to an empty string, so every request goes to a relative `/api/...` path on the app's own origin.

`pageTitle(name)` in `src/lib/title.ts` builds the translated browser tab title (`<svelte:head>`) for a page.

`src/lib/stories.ts` has the story types matching the API, the limits the server enforces (including `BLIND_WINDOW_MIN/MAX`), `limitLabel()` / `statusLabel()` (translated), `charCount()`, which counts characters like the server does (code points: `[...text].length`, not `text.length`), and `checkTurn()` / `maxTurnLength()`, a copy of the server's contribution rules for instant feedback. If the rules change, change both (`validateContribution` in `story_validate.go`). To agree exactly, the client trims and finds spaces with an explicit list of the characters Go's `unicode.IsSpace` accepts (`trimLikeServer`), not JavaScript's `\s` / `trim()`, which differ on U+0085 and U+FEFF. `looksLikeManySentences()` only drives a non-blocking hint, because the sentence rule is soft.

