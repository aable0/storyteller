# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Project

StoryTeller is a private web app where a group of friends write stories together, one turn at a time (async, strict round-robin, accounts required, EN/TR interface). The product description is in `README.md`. The **roadmap (source of truth for what to build next)** is in `docs/roadmap.md`. Read it before starting a phase.

The repo is **public** on GitHub (MIT). Never commit anything about the user's own server (SSH host, network, IPs, ports, backup setup): it goes in the git-ignored `docs/private/runbook.md` or `deploy/deploy.env`.

Scope rule: this is for a private friend group. Don't add public-scale features (moderation, rate limiting, turn timers, email/chat notifications…) unless the user asks. They are listed under "Later / if we go public" in the roadmap on purpose. Some features that were once postponed are now on the roadmap at the user's request: host skip/remove, edits, live updates (SSE) and Web Push. Build those as the roadmap describes.

## Layout

```
backend/                 Go module `storyteller` (Fiber v2, pgx v5)
  cmd/main.go            entry point: loads env, connects DB, builds the app (routes.NewApp), listens on :3000
  config/                env var access (godotenv)
  internal/db/           pgx pool + queries
  internal/handlers/     HTTP handlers
  routes/routes.go       NewApp (error handler, middleware) + route registration (`/api/...`)
  Dockerfile             production API image (static binary on distroless)
client/                  SvelteKit (Svelte 5 runes) + TypeScript + Tailwind 3
  src/routes/            pages (file-based routing)
  src/components/        shared components (`ui/`: the design system's building blocks)
  src/lib/               `$lib` alias (`src/lib/paraglide/` is generated, never edit it)
  messages/              UI translations: en.json, tr.json
  project.inlang/        Paraglide (i18n) settings
  Dockerfile, Caddyfile  production web image (static build served by Caddy, /api proxied)
.github/workflows/ci.yml  CI on every push: gofmt, vet, build, DB tests; check, lint, test, build; both images
deploy/                  production: compose.yaml, .env.example, deploy.sh (+ git-ignored deploy.env), backup.sh, restore-check.sh (see docs/deploy.md)
docs/                    roadmap.md, architecture.md, api.md, decisions.md, deploy.md, ui-guide.md, ui-audit.md, handoff.md (session-to-session notes)
  private/               git-ignored: runbook.md, this deployment's own server details
```

## Commands

Database (run from the repo root):
- Start / stop: `docker compose up -d` / `docker compose down` (`down -v` wipes all data)
- SQL shell: `docker compose exec db psql -U storyteller` (add `-d storyteller_test` for the test DB)

Backend (run from `backend/`):
- Run: `go run ./cmd/main.go` (needs `backend/.env` and the Docker DB; migrations apply on startup)
- Build / vet / test: `go build ./... && go vet ./... && go test ./...`
- DB tests are **skipped** unless `TEST_DATABASE_URL` is set. Run them with `TEST_DATABASE_URL='postgres://storyteller:storyteller@localhost:5432/storyteller_test?sslmode=disable' go test ./...`
- Format: `gofmt -w .`

Client (run from `client/`):
- Install: `npm install`
- Dev server: `npm run dev` (http://localhost:5173)
- Type check: `npm run check` (compiles the translations first)
- Lint / format: `npm run lint` / `npm run format` (lint also checks the translation keys and the colour contrast)
- Tests: `npm test` (Vitest + Testing Library, `*.test.ts` next to the code)

Production (generic runbook in `docs/deploy.md`, this server's details in the git-ignored `docs/private/runbook.md`):
- Deploy the current commit: `./deploy/deploy.sh` (builds on the server over SSH, then `docker compose up -d` in `~/story-teller`)
- Never run `docker compose down -v` in `~/story-teller` on the server: it deletes every story

Tools available on the dev machine: Go, Node, Docker. `psql` is **not** installed on the host. Use `docker compose exec db psql ...` instead.

## Conventions

- **Go:** gofmt formatting. Never ignore returned errors. Handlers return JSON. Keep SQL in `internal/db`. Schema changes go in a new numbered file in `internal/db/migrations/` (never edit an applied one). Use pgx v5 only (never the v3 `github.com/jackc/pgx` import).
- **Svelte:** Svelte 5 runes (`$props`, `$state`, `$derived`) and the new event syntax (`onsubmit`, not `on:submit`). Use Prettier settings from `client/.prettierrc` (tabs, single quotes, width 100).
- **UI design:** follow `docs/ui-guide.md`: build with the `src/components/ui/` components and the token classes from `client/tokens.js` (not Tailwind's own grays/blues), dark only. A new colour combination goes into `scripts/check-contrast.js`.
- **UI text:** never hard-code user-facing strings. Add each one to both `client/messages/en.json` and `client/messages/tr.json` (`npm run lint` fails if the keys differ), then use it with `import { m } from '$lib/paraglide/messages'` and `m.some_key()`. Keys are `snake_case`, prefixed by page or area (`login_*`, `nav_*`, `error_*`).
- **API errors:** return a stable machine-readable error code alongside the message, so the frontend can translate it.
- **Security:** never commit `.env` files or secrets. Never log passwords or tokens.

## Workflow

- Work one roadmap phase at a time. Start a phase in plan mode and get the user's approval before implementing.
- About **one commit per roadmap task**, committed directly to `main` (solo project). Commit messages explain *why*.
- **Docs are updated in the same commit as the code they describe:**
  - `docs/api.md` when endpoints, request/response shapes, or error codes change
  - `docs/architecture.md` when structure, data model, or request flow changes
  - `docs/decisions.md` when a non-obvious choice is made (library, pattern, trade-off)
  - `docs/roadmap.md` to tick roadmap checkboxes, and `README.md` to keep its features and *Getting Started* accurate
- Write tests within the phase that introduces the code, not later.
- The user is learning Go/Svelte/Claude Code. After each task, give a short walkthrough of what changed and why.
- Before declaring a phase done: build, vet, test, `npm run check`, and suggest the user run `/code-review`.

### Starting a phase

1. Read `docs/handoff.md` first. It contains the state left by the previous session, plus any open items and manual steps.
2. Read the phase in `docs/roadmap.md`, then propose a plan (plan mode) before writing code.

### Ending a phase (handoff)

The user starts each phase in a fresh session (`/clear`), so nothing from the conversation carries over. When a phase is done:

1. **Rewrite `docs/handoff.md`** (replace it, don't append) with:
   - the phase that was just finished and a short summary of what was built,
   - anything left undone, postponed, or that the user still has to do manually (e.g. change a password, install a tool),
   - notes and pitfalls the next phase should know about,
   - which phase comes next.

   Commit it as the final commit of the phase.
2. **Finish with a "How to start Phase N" message** to the user, containing:
   - a 2–3 line recap of the finished phase,
   - any manual steps they must do *before* starting the next session,
   - the exact steps: `/clear`, then Shift+Tab to plan mode, then the prompt to paste, given in a code block (e.g. `Let's do Phase N of the roadmap.`),
   - one or two sentences on what Phase N will involve, so they know what to expect.
