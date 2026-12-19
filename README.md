# StoryTeller

Write stories with your friends, one turn at a time.

Someone starts a story, everyone adds the next bit when it's their turn, and nobody knows where it's going to end up.

- **It's slow on purpose.** There's no live session. You see it's your turn, read what the others wrote, and write your part whenever you get to it, in five minutes or two days.
- **It ends up as a book.** When the story is done, it goes into the library, where you can reread it, download it as a PDF, or share a link to it.

It runs in the browser and can be installed on a phone. The interface is in English and Turkish, and stories can be in any language.

It's live at [teller.able0.art](https://teller.able0.art) for my friend group, so signing up needs our code. To use it with your own friends, run your own copy (see [Run it yourself](#run-it-yourself)).

![A finished story, with each writer's parts in their own colour](docs/screenshot.png)

## Start here

1. Sign up and create a story. Pick how much each turn can add (one word, one sentence, or up to a number of characters), and whether everyone sees the whole story or only the last few parts.
2. Copy the invite link and send it to your friends. Whoever opens it joins the story, at the end of the turn order.
3. Write the first part. The turn passes to the next person, and the dashboard shows you which stories are waiting for you.
4. Turn on notifications in Settings if you want your phone to tell you when it's your turn.
5. When the story feels finished, end it. Then press the A¹² button to see who wrote what.

## What's inside

| Part | What it does |
| --- | --- |
| Turns | Strict round-robin: only the person whose turn it is can write. There are no timers, but the host can skip a turn that's stuck. |
| Limits | One word, one sentence, or up to *N* characters per turn, set by the host for each story. |
| Blind mode | While the story is being written, everyone sees only the last 1–10 parts. The whole story is revealed when it ends. |
| Members | Anyone with the invite link joins. The host can remove someone, and choose whether they may come back. |
| Edits | You can fix your own parts while the story is active. The host's edits apply at once; everyone else's go to the host to approve. |
| Live updates | Open pages update as soon as someone writes, without a refresh. |
| Notifications | Your turn, someone wrote, an edit was answered, a story ended. They never contain story text. |
| Library | Finished stories to reread, with author colours, a book-style PDF and a public read-only link. |

## Good to know

- Nothing can be deleted, and edits lock when the story ends.
- Blind or not is chosen when you create a story and can't be changed later.
- "One sentence" is a soft rule: the app hints and checks a little. Only the character limit is strict.
- You can't leave a story yourself, and invite links never expire. The host can remove members.
- On iPhone, notifications only work after Share → Add to Home Screen, and you open the app from there.
- In Brave, turn on "Use Google services for push messaging" in `brave://settings/privacy` and restart Brave, or notifications won't work.
- The PDF covers Latin scripts (Turkish included).
- There's no password reset. That's on purpose, along with the other things a public site would need (see the [roadmap](docs/roadmap.md#later--if-we-go-public)).

## Run it yourself

You need [Go](https://go.dev/dl/) 1.26 or newer, [Node.js](https://nodejs.org/) 20 or newer, and [Docker](https://docs.docker.com/get-docker/) with Compose for the database.

```sh
docker compose up -d                     # PostgreSQL on localhost:5432

cd backend
cp .env.example .env                     # then set SECRET_KEY (openssl rand -base64 48)
go run ./cmd/main.go                     # API on http://localhost:3000

cd ../client                             # in another terminal
cp .env.example .env
npm install
npm run dev                              # http://localhost:5173
```

Database migrations run when the backend starts. Signing up is open in development; set `REGISTRATION_CODE` in `backend/.env` to require a code. Push notifications are off until you set the `VAPID_*` variables (`go run ./cmd/vapid` makes the keys). The first `npm run dev` needs internet access, because the translation tool downloads its plugins once.

Run the tests with `go test ./...` in `backend/` and `npm test` in `client/`. The backend's database tests only run when `TEST_DATABASE_URL` is set:

```sh
TEST_DATABASE_URL='postgres://storyteller:storyteller@localhost:5432/storyteller_test?sslmode=disable' go test ./...
```

`npm run check` type-checks the client, and `npm run lint` also checks that the two languages have the same messages and that the colours have enough contrast.

To put it on a server, read [`docs/deploy.md`](docs/deploy.md). It runs with Docker Compose behind an HTTPS reverse proxy, and covers updates, the sign-up code, push keys and nightly backups.

The code is split into `backend/` (Go, [Fiber](https://gofiber.io/), [pgx](https://github.com/jackc/pgx), PostgreSQL) and `client/` (SvelteKit with Svelte 5, TypeScript, Tailwind). If you want to change something, start with [`docs/architecture.md`](docs/architecture.md) for how it fits together, [`docs/api.md`](docs/api.md) for the endpoints, [`docs/decisions.md`](docs/decisions.md) for why things are the way they are, and [`CLAUDE.md`](CLAUDE.md) for the rules the code follows.

## Credits and licence

Most of the code was written with [Claude Code](https://claude.com/claude-code), one phase of the [roadmap](docs/roadmap.md) at a time; [`docs/handoff.md`](docs/handoff.md) is the note each session left for the next.

It's released under the [MIT](LICENSE) licence. The fonts, [Newsreader](https://github.com/productiontype/Newsreader) and [Inter](https://rsms.me/inter/), are under the SIL Open Font License 1.1. The PDF's copy of Newsreader is in `backend/internal/pdf/fonts/`, with its licence.
