# StoryTeller

StoryTeller is a small web app for writing stories together with friends, one turn at a time.

The person who creates a story (the **host**) invites friends with a link. Members take turns in a fixed order (strict round-robin), each adding the next piece of the story. It is **asynchronous and long-running**: there's no live session to stay in. You open the app, see it's your turn, read what the others wrote, and write your part whenever you get to it, whether that's in five minutes or two days. When the host decides the story is finished, they end it and it moves into the **library**, where members can reread it and share a read-only link.

It's built for a private group of friends, not as a public platform. Problems that only matter at public scale (moderation, abuse protection, stalled players, scaling) are deliberately postponed. See [Later / if we go public](#later--if-we-go-public).

---

## How it works

- **Accounts are required.** Everyone signs up and logs in.
- **Stories:**
  - Any user can create a story and becomes its host.
  - The host sets the **contribution limit** for that story: one word, one sentence, or up to *N* characters.
  - The host shares an **invite link**. Anyone with an account who opens it joins the story and is **added to the end of the turn order**, even if the story has already started.
- **Turns:**
  - **Strict round-robin.** Only the member whose turn it is can write. There are no timers and no skipping.
  - Every member can read the whole story so far at any time.
- **Ending:** only the host can end a story, and there is no fixed length. Ended stories are read-only.
- **"Your turn":** notifications are in-app only for now. The dashboard marks stories that are waiting for you.
- **Library:** finished stories can be reread by their members and shared through a public read-only link.
- **Languages:** the interface is available in **English and Turkish**. Stories can be written in any language.

## Tech stack

| Part     | Tech                                         |
| -------- | -------------------------------------------- |
| Backend  | Go, [Fiber](https://gofiber.io/), pgx (v5)   |
| Database | PostgreSQL                                   |
| Frontend | SvelteKit (Svelte 5), TypeScript, Tailwind   |
| Auth     | bcrypt password hashes, JWT in an httpOnly cookie |

---

## Roadmap

Each phase should end with something that works and can be tried out. Tests are written within each phase, not saved for the end.

### Phase 0: Clean up what exists 🧹 ✅
- [x] Stop tracking `backend/.env`. Add it to `.gitignore`, add a `backend/.env.example`, and change the secrets currently in it.
- [x] Add a `docker-compose.yml` that runs a local PostgreSQL for development.
- [x] Add database migrations (e.g. [goose](https://github.com/pressly/goose) or [golang-migrate](https://github.com/golang-migrate/migrate)). There's currently no schema in the repo, not even for `users`.
- [x] Fix the backend issues found during review:
  - [x] Use only pgx v5. `pgx` v3 and v5 are both imported, so "user not found" is never detected.
  - [x] Handle the errors from password hashing and token creation instead of ignoring them.
  - [x] Don't reveal whether a username exists on login. Return the same error for "no such user" and "wrong password".
  - [x] Make missing config fail safely: read `PRODUCTION`, CORS origins and the port from the environment.
- [x] Frontend: read the API URL from env (`PUBLIC_API_URL`) instead of hard-coding it.
- [x] Write the *Getting Started* section below.

### Phase 1: Finish authentication 🔒 ✅
- [x] Add auth middleware that verifies the JWT cookie and puts the user in the request context.
- [x] Add a `POST /api/logout` endpoint (clears the cookie) and a `GET /api/me` endpoint (returns the current user).
- [x] Validate signup on the server: username format, email format, password length, and clear errors for "username/email already taken".
- [x] Frontend:
  - [x] Keep a session store (filled from `/api/me`).
  - [x] Show errors on the login and signup forms.
  - [x] Redirect after login and signup.
  - [x] Protect routes so logged-out users go to the login page.
  - [x] Add a logout button.
- [x] Tests: backend handler tests for register, login, logout, me and the middleware.

### Phase 2: i18n and app shell 🌍 ✅
- [x] Set up i18n in SvelteKit (e.g. [Paraglide](https://inlang.com/m/gerre34r/library-inlang-paraglideJs) or `svelte-i18n`) with `en` and `tr`.
- [x] Move all existing UI text into translation files.
- [x] Add a language switcher that remembers your choice.
- [x] Build an app layout with navigation (Dashboard, Library, Profile/Logout) to replace the SvelteKit template home page.
- [x] Make sure the API returns error *codes* the frontend can translate, not only English messages.

> i18n comes before the main features on purpose. Adding it later means reworking every page.

### Phase 3: Core story loop 📖 ✅
The heart of the app, built as one complete slice from database to UI.
- [x] Database:
  - [x] Add `stories` (host, title, contribution limit, status: `active` or `finished`, timestamps).
  - [x] Add `story_members` (story, user, turn position, joined at).
  - [x] Add `contributions` (story, author, text, turn number, created at).
- [x] Create a story: the host picks a title and contribution limit (word, sentence or *N* characters) and becomes the first member.
- [x] Invite link: a random token per story.
  - [x] Opening the link while logged out goes through login or signup and **comes back to the join page**.
  - [x] Joining adds you to the end of the turn order.
- [x] Taking turns:
  - [x] The server works out whose turn it is (strict round-robin) and **rejects contributions from anyone else**.
  - [x] A uniqueness constraint on `(story, turn number)` stops two submissions from taking the same turn.
  - [x] The server enforces the contribution limit.
- [x] Story page (the current `/tellStory` mockup becomes this):
  - [x] Shows the full story and the list of members in turn order, with the current turn highlighted.
  - [x] Shows a writing box only when it's your turn.
- [x] The host can end a story. Its status becomes `finished` and no more contributions are accepted.
- [x] Tests: turn order (including members who join mid-story), limit enforcement, rejected out-of-turn writes, and the end-story permission.

### Phase 4: Dashboard and library 📚 ✅
- [x] Dashboard: a list of your active stories, with a **"Your turn"** badge and a count of stories waiting for you in the navigation.
- [x] Library: finished stories you were a member of, shown in a book-like reading view.
- [x] Public read-only share link for finished stories, which works without logging in.
- [x] Auto-refresh without real-time: the story page and dashboard refetch when you come back to the tab, and poll lightly (about every 20 s) while the tab is visible. No polling in hidden tabs, no refresh while a turn is being sent, and text being typed is kept. The tab title shows when it's your turn.
- [x] Polish: empty states, loading states, and a layout that works on phones (most turns will probably be written on a phone).

### Phase 5: Deploy 🌐
- [ ] Decide on hosting (a small VPS with Docker Compose, Fly.io, Railway, …).
- [ ] Production Dockerfiles for the backend and frontend. Switch SvelteKit from `adapter-auto` to an explicit adapter.
- [ ] HTTPS, secure cookies, and production CORS settings.
- [ ] Automated database backups. The stories are the whole point of the app, so don't lose them.
- [ ] CI (GitHub Actions): `go vet`, `go test`, `npm run check` and `npm run lint` on every push.

### Later / if we go public
These were left out on purpose. Reconsider them if the app grows beyond our friend group.
- Email, browser push or Telegram/Discord "your turn" notifications.
- Live updates (SSE or WebSockets) instead of polling. **Planned** once the app has proven fun with friends; Phase 4's polling is the stopgap (see `docs/decisions.md`).
- Turn timers, letting the host skip or kick a member, and leaving a story.
- Editing or undoing your last contribution.
- Profiles and avatars.
- Moderation, rate limiting, abuse protection and password reset.
- Tags, search and public discovery of stories.

---

## Assumptions (open to change)

These decisions weren't discussed explicitly and were filled in with simple defaults:

- A contribution **can't be edited or deleted** once it's submitted.
- A **"one sentence"** limit is a soft rule (UI hint plus a basic check). Only the character limit is strictly enforced.
- Members **can't leave** a story yet, and the turn order can't be rearranged.
- The **host is also a normal player** and takes the first turn.
- Invite links **never expire** and can be used by any number of people.
- Only story **members** can see an active story. Public share links exist only for finished stories.

---

## Getting Started

### Prerequisites
- [Go](https://go.dev/dl/) 1.26 or newer
- [Node.js](https://nodejs.org/) 20 or newer
- [Docker](https://docs.docker.com/get-docker/) with Docker Compose (runs the database)

### Installation

1. **Start the database** (from the repo root):
   ```sh
   docker compose up -d
   ```
   This runs PostgreSQL on `localhost:5432` with dev-only credentials and creates two databases: `storyteller` and `storyteller_test`.

2. **Configure and run the backend:**
   ```sh
   cd backend
   cp .env.example .env
   # Put a real secret in .env:
   #   SECRET_KEY=<output of: openssl rand -base64 48>
   go run ./cmd/main.go
   ```
   The API listens on http://localhost:3000. Database migrations are applied automatically on startup. If a setting is missing or invalid, the backend lists the problem and exits.

3. **Configure and run the client** (in another terminal):
   ```sh
   cd client
   cp .env.example .env
   npm install
   npm run dev
   ```
   Open http://localhost:5173. You'll be sent to the login page; use **Sign up** to create an account. The interface follows your browser's language (English or Turkish); switch it with the language menu.

   The first `npm run dev` or `npm run check` needs internet access: Paraglide (i18n) downloads its inlang plugins once and caches them in `client/project.inlang/cache/`.

### Tests and checks

```sh
# Backend (from backend/)
go build ./... && go vet ./... && go test ./...

# Include the tests that need the database (Docker must be running):
TEST_DATABASE_URL='postgres://storyteller:storyteller@localhost:5432/storyteller_test?sslmode=disable' go test ./...

# Client (from client/)
npm run check   # also compiles the translations
npm run lint    # also checks that en.json and tr.json have the same keys
```

Without `TEST_DATABASE_URL`, the database tests are skipped, not failed.

### Useful commands

- Open a SQL shell: `docker compose exec db psql -U storyteller`
- Stop the database: `docker compose down` (data is kept)
- Reset the database completely: `docker compose down -v` (deletes all data; migrations recreate the tables on the next backend start)

---

## License

No license yet. This is a private project.
