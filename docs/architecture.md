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
- The **backend** is a JSON API built with Go Fiber. CORS allows the dev client origin with credentials.
- The **database** is PostgreSQL, accessed with a `pgxpool` connection pool held in the global `db.DB`.

## Backend

| Package              | Responsibility                                                       |
| -------------------- | -------------------------------------------------------------------- |
| `cmd`                | `main.go`: load `.env`, connect DB, configure CORS, register routes, listen |
| `config`             | Reads environment variables (`POSTGRES_URL`, `SECRET_KEY`, `PRODUCTION`) |
| `internal/db`        | Connection pool and SQL queries (`CreateUser`, `GetUSerbyUsername`)  |
| `internal/handlers`  | HTTP handlers (`Register`, `Login`, `Test`) and password/JWT helpers |
| `routes`             | Maps URLs to handlers                                                |

### Authentication flow

1. `POST /api/register` or `POST /api/login` with JSON credentials.
2. On register, the password is hashed with bcrypt (cost 14) and the user is inserted.
3. The backend signs a JWT (HS256, `SECRET_KEY`) with claims `username`, `email`, `exp` (24h).
4. The JWT is set as the `jwt` cookie: `HttpOnly`, `SameSite=Strict`, `Secure` when `PRODUCTION` isn't `false`.
5. *(planned, Phase 1)* Middleware verifies the cookie on protected routes, and `GET /api/me` returns the current user.

## Data model

There's currently **no schema or migration in the repo**. The code assumes a `users` table exists:

| Table   | Columns (as used by the code)       |
| ------- | ----------------------------------- |
| `users` | `username`, `email`, `password` (bcrypt hash) |

*(planned, Phase 0)* Migrations will define this table properly. *(planned, Phase 3)* `stories`, `story_members` and `contributions` will be added (see the roadmap in `README.md`).

## Client

| Route        | State                                                          |
| ------------ | -------------------------------------------------------------- |
| `/`          | SvelteKit template page (to be replaced in Phase 2)            |
| `/login`     | Form that posts to `/api/login`. The result is only logged to the console |
| `/signup`    | Form that posts to `/api/register`. The result is only logged to the console |
| `/tellStory` | Static mockup of the story view (hard-coded messages)          |

Shared component: `src/components/FormElement.svelte` (a labelled input with a bindable value).

## Known issues

Tracked in Phase 0 of the roadmap: the committed `.env`, mixed pgx v3/v5 imports, ignored errors, the login response revealing whether a username exists, and hard-coded URLs and CORS origins.
