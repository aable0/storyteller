# StoryTeller

A small web app for writing stories together with friends, one turn at a time.

The person who creates a story (the **host**) invites friends with a link. Members take turns in a fixed order, each adding the next piece of the story. It's **asynchronous and long-running**: there's no live session to stay in. You open the app, see it's your turn, read what the others wrote, and write your part whenever you get to it, whether that's in five minutes or two days. When the host decides the story is finished, it moves into the **library**, where members can reread it, download it as a little book (PDF) and share a read-only link.

**Live at [teller.able0.art](https://teller.able0.art).** It's run for one group of friends, so signing up needs their invite code. To try it yourself, run your own copy (see [Getting Started](#getting-started), or [`docs/deploy.md`](docs/deploy.md) to host it).

It's built for a private group, not as a public platform: things that only matter at public scale (moderation, rate limiting, password reset…) are deliberately left out. See [Later / if we go public](docs/roadmap.md#later--if-we-go-public).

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

| Part     | Tech                                                              |
| -------- | ----------------------------------------------------------------- |
| Backend  | Go, [Fiber](https://gofiber.io/) v2, [pgx](https://github.com/jackc/pgx) v5, [goose](https://github.com/pressly/goose) migrations |
| Database | PostgreSQL                                                        |
| Frontend | SvelteKit (Svelte 5, static build), TypeScript, Tailwind, [Paraglide](https://inlang.com/m/gerre34r/library-inlang-paraglideJs) (i18n) |
| Live     | Server-Sent Events for live updates, Web Push (VAPID) for notifications |
| Auth     | bcrypt password hashes, JWT in an httpOnly cookie                 |
| Deploy   | Docker Compose: Caddy (static app + `/api` proxy), the Go API on distroless, Postgres |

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

### Hosting your own

[`docs/deploy.md`](docs/deploy.md) walks through running it on a Linux server with Docker Compose behind an HTTPS reverse proxy: first-time setup, deploying updates, the sign-up code, push keys, and nightly backups with a restore drill.

---

## Documentation

| Doc | What's in it |
| --- | --- |
| [`docs/roadmap.md`](docs/roadmap.md) | How it was built, phase by phase, what's left out on purpose, and the default assumptions |
| [`docs/architecture.md`](docs/architecture.md) | Structure, data model and request flow, backend and client |
| [`docs/api.md`](docs/api.md) | Every endpoint, its request and response shapes, and the error codes |
| [`docs/decisions.md`](docs/decisions.md) | Why things are the way they are: libraries, patterns, trade-offs |
| [`docs/deploy.md`](docs/deploy.md) | Self-hosting guide |
| [`docs/ui-guide.md`](docs/ui-guide.md) | The design system: tokens, components, rules |

### Built with Claude Code

Most of this was written in sessions with [Claude Code](https://claude.com/claude-code), one roadmap phase per session. That's why the repo has a [`CLAUDE.md`](CLAUDE.md) (the project rules it follows), a [`docs/handoff.md`](docs/handoff.md) (the note each session leaves for the next) and a [`docs/ui-audit.md`](docs/ui-audit.md) (a UI review done before the redesign). Each phase was planned first and shipped with its tests.

---

## License

[MIT](LICENSE).

The PDF font, [Newsreader](https://github.com/productiontype/Newsreader) (its static Regular and SemiBold "16pt" files), is bundled in `backend/internal/pdf/fonts/` under the SIL Open Font License 1.1 (`OFL.txt` there).

The interface fonts, [Inter](https://rsms.me/inter/) and [Newsreader](https://github.com/productiontype/Newsreader), are installed from npm (`@fontsource-variable/inter` and `@fontsource-variable/newsreader`) and bundled into the client, both under the SIL Open Font License 1.1 (the licence is in each package).
