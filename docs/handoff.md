# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 0: Clean up what exists (2026-11-21).

**Next:** Phase 1: Finish authentication.

## What Phase 0 built

- `backend/.env` is untracked and git-ignored. `backend/.env.example` and `client/.env.example` document every variable. The local secrets were regenerated, and the old database is gone.
- `docker-compose.yml` runs Postgres 19 on `127.0.0.1:5432` with the `storyteller` (dev) and `storyteller_test` (tests) databases.
- Migrations: goose, with SQL files in `backend/internal/db/migrations/` embedded in the binary and applied on startup under an advisory lock. `00001_create_users.sql` creates `users(id, username, email, password_hash, created_at)`.
- Config: `config.Load()` validates everything at startup and exits listing all problems. `PRODUCTION` defaults to `true`. `CORS_ORIGINS` and `PORT` come from env. Handlers get config via `handlers.New(cfg)`.
- Bug fixes: pgx v5 only, with an `ErrUserNotFound` sentinel. Login gives an identical 401 `invalid_credentials` for an unknown user or a wrong password, with timing equalised by a dummy bcrypt check. Hash and token errors are handled. The password hash is no longer printed.
- Every error response is `{success:false, code, message}`. Use `errorResponse()` and the `code*` constants in `internal/handlers/handler.go`, and list new codes in `docs/api.md`.
- Client: API calls use `apiUrl()` from `$lib/api` (`PUBLIC_API_URL`). The whole client was Prettier-formatted, so `npm run lint` passes.
- Tests:
  - config validation, and the password/JWT helpers;
  - DB-backed tests for the not-found case and identical login failures.
- Getting Started is written in `README.md`, and `CLAUDE.md` commands are updated.

## Open items / manual steps

- **Not done in Phase 0:** a manual browser check of signup and login through the UI. Curl, a CORS preflight check and a Vite env check covered the same paths. It's worth clicking through once (`docker compose up -d`, backend, `npm run dev`, sign up at `/signup`, then check the `jwt` cookie in devtools).
- The DB container uses `restart: unless-stopped`, so it comes back after a reboot until you run `docker compose down`.
- Nothing needs rotating: the old database password was local-only and isn't reused.

## Notes and pitfalls for Phase 1

- **The JWT has no user id.** Claims are only `username`, `email` and `exp`. The Phase 1 middleware and `/api/me` should put the user id in the token (e.g. `sub`) and load the user by id.
- **Signup has no validation.** A duplicate username or email currently returns a 500 `internal_error`. Detect the unique violation (pgx `*pgconn.PgError` with code `23505`, and the constraint name `users_username_key` or `users_email_key`) and return `username_taken` / `email_taken`.
- **Uniqueness is case-sensitive**, so "Alice" and "alice" can both register. Decide on normalisation, e.g. lowercase usernames and emails, or a new migration with unique indexes on `lower(...)`.
- **bcrypt cost 14 takes about 2 s per hash** on this machine, and every login and signup pays it. Consider lowering it to 12. The `bcryptCost` constant is in `internal/handlers/auth.go`, and `dummyHash` follows it automatically.
- **Logout:** clearing the cookie needs the same `Path=/` and `SameSite`. Reuse the pattern in `setAuthCookie`.
- **Tests:**
  - Plain `go test ./...` **skips** DB tests. Set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows, because packages run in parallel on the same DB. Use `testdb.UniqueName()` for usernames.
  - Handler tests follow `internal/handlers/login_test.go` (`app.Test(req, -1)`; the `-1` disables the timeout, which slow bcrypt would otherwise hit).
- **Frontend forms** still use the old `on:submit|preventDefault` syntax and only `console.log` the result, ignoring `code`. Phase 1 rewrites them (runes and `onsubmit`). Phase 2 translates the codes.
- `db.DB` is still a package global. That's fine for now.
- `go.mod` requires Go 1.26 or newer. Fiber v2 is marked deprecated upstream; staying on it is recorded in `docs/decisions.md`.
- npm 11 blocks esbuild's postinstall script during `npm install`. That's harmless, and Vite works.
