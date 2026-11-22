# StoryTeller

StoryTeller is a small web app for writing stories together with friends, one turn at a time.

The person who creates a story (the **host**) invites friends with a link. Members take turns in a fixed order (strict round-robin), each adding the next piece of the story. It is **asynchronous and long-running**: there's no live session to stay in. You open the app, see it's your turn, read what the others wrote, and write your part whenever you get to it, whether that's in five minutes or two days. When the host decides the story is finished, they end it and it moves into the **library**, where members can reread it and share a read-only link.

It's built for a private group of friends, not as a public platform. Problems that only matter at public scale (moderation, abuse protection, scaling) are deliberately postponed. See [Later / if we go public](#later--if-we-go-public).

---

## How it works

- **Accounts are required.** Everyone signs up and logs in.
- **Stories:**
  - Any user can create a story and becomes its host.
  - The host sets the **contribution limit** for that story: one word, one sentence, or up to *N* characters.
  - The host also picks the **visibility mode**, which can't be changed later: **full** (everyone sees the whole story) or **blind** (while the story is being written, everyone, the host included, sees only the last *N* parts, 1–10; the whole story is revealed when it ends).
  - The host shares an **invite link**. Anyone with an account who opens it joins the story and is **added to the end of the turn order**, even if the story has already started.
  - The host can **remove** a member (anyone but themselves). The member's past turns stay in the story under their name. The host chooses whether they may rejoin with the invite link or are blocked from it.
- **Edits:** while a story is active, members can fix their **own** parts ("Edit my parts"). The host's edits apply at once; anyone else's go to the host, who approves or rejects them. Nothing can be deleted, and edits lock once the story ends. In a blind story only the visible parts can be edited.
- **Turns:**
  - **Strict round-robin.** Only the member whose turn it is can write. There are no timers, but the host can **skip** the current turn (anyone's, their own included) and it passes to the next member.
  - Every member can read the story so far at any time: all of it, or in a blind story only the last *N* parts.
- **Ending:** only the host can end a story, and there is no fixed length. Ended stories are read-only.
- **"Your turn":** the dashboard marks stories that are waiting for you, and open pages update as soon as something changes (live updates). The app can be installed on a phone ("Add to Home Screen"), and **push notifications** (turned on per device in Settings) say when it's your turn, when someone writes, when the host answers an edit, and when a story ends. They never contain story text.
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

> **Phases 5–11 were added before deploying** (see `docs/decisions.md`), and Web Push comes after Deploy. In every one of these phases, all new UI text is in English and Turkish, and the phase has its own tests.
>
> **Blind mode is enforced by the server, and every later phase must respect it.** While a blind story is active, its hidden text never leaves the API. That covers story pages, edit requests, live-update events and notifications. Events and notifications never carry story text.

### Phase 5: Host turn controls 🎛️ ✅
- [x] **Skip:** the host can skip the current turn, anyone's, their own included. The turn passes to the next member. The skip is recorded, so turn numbers stay in order and blind mode can leave skips out. For now it isn't shown in the story view.
- [x] **Remove:** the host can remove any member except themselves.
  - [x] Their past contributions stay, still under their name (byline, "who wrote what", public page).
  - [x] If it was their turn, the turn passes to the next member.
  - [x] When removing someone, the host chooses between two options:
    - **allow rejoining:** the invite link works for them again and adds them at the end of the turn order;
    - **block:** the invite link refuses them.
  - [x] A removed member loses access. The story leaves their dashboard and library, and its pages answer as if they had never been a member.
- [x] **Turn order with gaps:** today the next turn is "position mod member count, plus 1", which assumes positions 1…N with no gaps. Removing someone breaks that, so the next turn becomes "the next remaining position".
- [x] **Tests:**
  - skipping (including the host's own turn);
  - removing the turn holder;
  - rejoining versus being blocked;
  - a removed member getting 404s;
  - turn order after removals and rejoins.

### Phase 6: Blind mode 🙈 ✅
- [x] **Visibility mode:** chosen when the story is created and locked afterwards. It is either `full` (everyone sees everything, as now) or `blind` with a number *N* from 1 to 10.
- [x] **Blind stories:** while active, every member, the host included, sees only the last *N* written contributions (skips don't count). The full story unlocks once it's finished (library and share link).
- [x] **Server-side:** the API never sends hidden text (see the note above).
- [x] **UI:**
  - the mode on the create form;
  - the story page shows the mode and says that earlier text is hidden until the end.
- [x] **Tests:** the window of visible contributions (including skips), and that hidden text never leaves the API.

### Phase 7: Contribution edits ✏️ ✅
- [x] **No deleting.** Every edit locks once the story is finished.
- [x] **Edit requests:** members other than the host send an edit request (the proposed text) for any of their own contributions. The host approves or rejects it.
- [x] **Host edits:** the host's edits to their **own** contributions apply at once. The host can't edit other members' text.
- [x] **Rules for every edit:**
  - it must pass the story's contribution limit;
  - it never blocks the current turn: turns go on while a request is pending.
- [x] **Blind mode:** only contributions that are currently visible can be edited.
  - A pending request whose contribution drops out of view before the host answers is **dropped**, and the requester sees that it was. The host never sees hidden text.
- [x] **Seeing requests:**
  - the host sees pending requests;
  - the requester sees whether theirs was approved or rejected.
- [x] **Clean-up:** pending requests are dropped when the story is finished or the requester is removed.
- [x] **Tests:**
  - the request, approve and reject flow;
  - host edits;
  - limit checks;
  - edits locked after finishing;
  - the blind-mode rules.

### Phase 8: Author colours and book PDF 🎨 ✅
- [x] **Author colours:** "Show who wrote what" becomes colour coding.
  - Each member gets a colour, with a legend.
  - It appears on active stories, the library reader and public share pages.
  - It's off by default everywhere.
  - Colours must be readable on both the dark page and the paper page, and colour must not be the only way to tell authors apart.
- [x] **Book PDF:** finished stories get a direct `.pdf` download, from the library and from the public share page.
  - It matches the library's book layout.
  - It never has author colours.
  - Turkish and other Unicode text render correctly (embedded font).
- [x] **Tests.**

### Phase 9: Live updates (SSE) ⚡ ✅
- [x] **Server-Sent Events:** one-way pushes to open tabs (dashboard and story page) for:
  - a turn written or skipped;
  - a member joining or being removed;
  - an edit requested or applied;
  - a story finished.
- [x] **What's left out:** no typing indicators, no online presence.
- [x] **Event content:** an event says only *what* changed. The page then refetches through the normal API, so blind-mode filtering stays in one place.
- [x] **Typed text is kept** when an update arrives.
- [x] **Fallback:** polling and the refetch on returning to the tab stay.
- [x] **Tests.**

### Phase 10: UI/UX foundation: design system and app shell 🧭 ✅
The app should look and feel deliberate, and new UI should be built from shared parts instead of copied class strings. This covers how things work (layouts, flows), not only how they look.
- [x] **Audit:** screenshots of every page at phone width (about 390 px) and on desktop, in English and Turkish, with a list of the visual and UX problems (`docs/ui-audit.md`).
- [x] **Direction:** 2–3 mockups of the story page on a phone, in contrasting styles. The user picks one (or a mix). Light, dark or both is decided here too.
- [x] **Design tokens** in the Tailwind config: colours, type scale, spacing, radius and shadows.
  - Fonts are self-hosted and cover Turkish.
  - Text contrast meets WCAG AA. The author colours are re-checked against the new backgrounds.
- [x] **Components** in `src/components/ui/`: button, text input and textarea, card/panel, badge, inline confirmation, notice (error, stale, info), empty state and loading state.
- [x] **App shell** on the new system: header and navigation (with the "waiting" count), language switcher, page layout and the error page.
- [x] **Login and signup** rebuilt on it, as the first real pages.
- [x] **Rules written down:** which component to use when, so later UI stays consistent (`docs/ui-guide.md`).

### Phase 11: UI/UX: the pages 📱 ✅
- [x] **Rebuild every page** on the Phase 10 system, fixing the UX problems from the audit:
  - the dashboard;
  - the new-story form;
  - the story page, the most important screen (mostly used on phones): reading, writing your turn, the host's controls, edits and members;
  - the library, the reader and the public share page.
- [x] **Nothing that works today breaks:**
  - half-typed turns and edits survive refreshes and live updates;
  - blind mode, author colours and their legend;
  - the book PDF still matches the reader. If the reader's look changes, the PDF follows.
- [x] **Every page is checked** at about 390 px and on desktop, in both languages, with the keyboard (visible focus, labels).
- [x] **Tests.**

### Phase 12: Deploy 🌐 ✅
- [x] Decide on hosting (a small VPS with Docker Compose, Fly.io, Railway, …). → a single server with Docker Compose, behind Caddy (`docs/deploy.md`).
- [x] Production Dockerfiles for the backend and frontend. Switch SvelteKit from `adapter-auto` to an explicit adapter.
- [x] HTTPS, secure cookies, and production CORS settings. SSE must pass through the proxy: no response buffering, and long-lived connections allowed.
- [x] Automated database backups. The stories are the whole point of the app, so don't lose them.
- [x] CI (GitHub Actions): `go vet`, `go test`, `npm run check`, `npm run lint` and `npm test` on every push.

### Phase 13: Web Push notifications (PWA) 🔔 ✅
Comes after Deploy because phone push needs HTTPS, and iOS only delivers web push to an app added to the home screen. So it can only be tested properly on a deployed app.
- [x] **PWA basics:** a web app manifest, icons and a service worker, plus a note for iOS users about "Add to Home Screen".
- [x] **Settings:**
  - a per-user on/off toggle, on a new settings page;
  - clicking a notification opens the story.
- [x] **When to notify:**
  - **your turn;**
  - **turn completed:** sent to the other current members. The next player gets only "your turn", not both.
  - **edit requests:** submitted (to the host), approved or rejected (to the requester);
  - **story finished.**
- [x] **Content:** notifications are in the user's language and contain no story text.
- [x] **Keys:** VAPID keys are config. The private key is a secret and goes in `.env`.
- [x] **Tests.**

### Later / if we go public
These were left out on purpose. Reconsider them if the app grows beyond our friend group.
- Email or Telegram/Discord "your turn" notifications.
- Turn timers, and members leaving a story by themselves.
- Deleting contributions.
- Profiles and avatars.
- Moderation, rate limiting, abuse protection and password reset.
- Tags, search and public discovery of stories.

---

## Assumptions (open to change)

These decisions weren't discussed explicitly and were filled in with simple defaults:

- A contribution **can't be deleted** once it's submitted. Its author can edit it while the story is active (the host's own edits apply at once; others need the host's approval).
- A **"one sentence"** limit is a soft rule (UI hint plus a basic check). Only the character limit is strictly enforced.
- Members **can't leave** a story by themselves (the host can remove them), and the turn order can't be rearranged.
- The host can skip turns and remove members only while the story is **active**. A block can't be undone yet.
- The **host is also a normal player** and takes the first turn.
- Invite links **never expire** and can be used by any number of people (except someone the host removed and blocked).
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

   Push notifications are off unless you set the three `VAPID_*` variables. To try them locally, run `go run ./cmd/vapid`, paste its two lines into `.env`, and set `VAPID_SUBJECT` (e.g. `mailto:you@example.com`). Chrome allows push on `localhost`.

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
npm run lint    # also checks that en.json and tr.json have the same keys, and colour contrast
npm test        # component tests (Vitest)
```

Without `TEST_DATABASE_URL`, the database tests are skipped, not failed.

### Useful commands

- Open a SQL shell: `docker compose exec db psql -U storyteller`
- Stop the database: `docker compose down` (data is kept)
- Reset the database completely: `docker compose down -v` (deletes all data; migrations recreate the tables on the next backend start)

---

## License

No license yet. This is a private project.

The PDF font, [Newsreader](https://github.com/productiontype/Newsreader) (its static Regular and SemiBold "16pt" files), is bundled in `backend/internal/pdf/fonts/` under the SIL Open Font License 1.1 (`OFL.txt` there).

The interface fonts, [Inter](https://rsms.me/inter/) and [Newsreader](https://github.com/productiontype/Newsreader), are installed from npm (`@fontsource-variable/inter` and `@fontsource-variable/newsreader`) and bundled into the client, both under the SIL Open Font License 1.1 (the licence is in each package).
