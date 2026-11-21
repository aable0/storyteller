# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 1: Finish authentication (2026-11-21).

**Next:** Phase 2: i18n and app shell.

## What Phase 1 built

**Backend**
- **JWT and middleware:**
  - The JWT now holds only `sub` (user ID), `iat` and `exp`. Old Phase 0 tokens are rejected.
  - `RequireAuth` (`internal/handlers/middleware.go`) verifies the cookie and loads the user with `db.GetUserByID`. It stores the user in `c.Locals`, and handlers read it with `currentUser(c)`. Any failure is a 401 `unauthenticated`.
  - To protect a whole group in Phase 3: `api.Group("/stories", h.RequireAuth)`.
- **New endpoints:** `POST /api/logout` (public and idempotent; it clears the cookie through the shared `authCookie` builder) and `GET /api/me`. Login and register also return `user`.
- **Signup validation** (`validate.go`):
  - username: 3–20 ASCII letters, digits or `_`;
  - email: plain address, lowercased;
  - password: at least 8 characters and at most 72 bytes;
  - the checks run before bcrypt. Duplicates return 409 `username_taken` / `email_taken`.
- **Case-insensitive uniqueness:** migration `00002` adds unique indexes on `lower(username)` and `lower(email)`. Usernames keep their typed case, and login ignores case. `db.CreateUser` maps the unique violation by **index name** to `ErrUsernameTaken` / `ErrEmailTaken`, so don't rename those indexes.
- **bcrypt cost:** 14 → 12.

**Client**
- **SPA mode:** `ssr = false` in `src/routes/+layout.ts`.
- **Session:**
  - `src/lib/session.svelte.ts` holds `session.user` (`$state`).
  - `loadSession(fetch)` fills it once from `/api/me`.
  - `setUser()` and `logout()` update it.
- **Route groups:**
  - `src/routes/(app)/`: every page needs a login. The guard is in `+layout.ts`, and the layout has a minimal header with a Log out button.
  - `src/routes/(auth)/`: login and signup. A user who is already logged in is sent on.
- **Redirects:** `?redirectTo=` is honoured after login and signup, and it's checked by `safeRedirect()` in `src/lib/redirect.ts` (blocks open redirects).
- **API calls:** `api<T>()` in `src/lib/api.ts` never throws. It returns `{ok, data}` or `{ok:false, code}` (`network_error` when the backend is unreachable).
- **Error text:** `errorMessage(code)` in `src/lib/errors.ts` is the single map from codes to text.

**Tests and checks**
- **Tests:**
  - unit tests for `ParseToken` and validation;
  - DB-backed handler tests for register, login, logout, me and every middleware rejection case.
  - Handler tests build the app with `routes.Setup`, so the route wiring is tested too. The run had 89 passing tests and subtests with `TEST_DATABASE_URL`.
- **Browser check:** a click-through in Chrome. Phase 0's open item is now done. It covered:
  - the protected-page redirect;
  - the error messages;
  - a case-insensitive "taken" error;
  - signup going back to the original page;
  - reload staying logged in;
  - logout;
  - case-insensitive login;
  - the password-mismatch error.

## Open items / manual steps

- **Test accounts in the dev DB:** `curl_25031` and `Browser_Tester` were created during verification. Delete them if you like:
  `docker compose exec db psql -U storyteller -c "DELETE FROM users WHERE lower(username) IN ('curl_25031','browser_tester');"`
- **Open question for the user:** logins last **24 hours** with no renewal, while turns may be days apart, so friends will log in almost every visit. Options: a longer lifetime (e.g. 30 days) or sliding renewal in the middleware. Decide before Phase 3 or 4.
- **Phase 5 hosting constraint:** the cookie is `SameSite=Strict`, so the client and API must share a registrable domain (`app.example.com` + `api.example.com` works; two unrelated domains don't). See `docs/decisions.md`.

## Notes and pitfalls for Phase 2

- **Hard-coded English to move into translations:**
  - `src/lib/errors.ts`, the whole map; that file is the intended single swap point;
  - the login and signup pages (labels, headings, links, the username `title` tooltip);
  - the `(app)/+layout.svelte` header ("Signed in as", "Log out");
  - the `(app)/+page.svelte` placeholder.
- **Language choice is browser-side:** with `ssr = false`, detect and remember it in the browser (`localStorage` or a cookie read client-side, plus `navigator.language` as the default). Check that the chosen library (Paraglide or svelte-i18n) supports a client-only setup before committing to it.
- **The app shell** replaces the minimal header in `src/routes/(app)/+layout.svelte`. Keep the Log out button reachable there. In the browser test, a password manager's "save login?" bar covered the top-right corner just after signup. That's not our bug, but avoid placing the only logout control where such bars appear.
- **Error codes:** the API already returns stable codes everywhere (roadmap item "make sure the API returns error codes"). Mostly verify it, and add any new codes to both `errors.ts`/translations and `docs/api.md`.

## Notes for Phase 3 (good to know early)

- **Expired logins mid-session:** `session.user` stays set until a reload, and `api()` treats a 401 `unauthenticated` like any other error. Only `/api/me` is protected today, so this doesn't matter yet. Once story endpoints are protected, handle `unauthenticated` centrally: clear `session.user` and go to `loginUrl(current path)`.
- **Invite links:** the join page must live under `src/routes/(app)/`, so the guard sends logged-out visitors through login or signup and back via `redirectTo`. The links between login and signup keep `redirectTo`.
- **Test usernames:** tests that register through the API must use `testdb.UniqueUsername()`. `testdb.UniqueName()` is longer than the 20-character limit. Direct `db.CreateUser` inserts skip validation, so `UniqueName` is fine there.

## Unchanged from before

- **Tests:**
  - Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows (packages run in parallel on one DB).
- **Database:**
  - `db.DB` is still a package global.
  - The DB container has `restart: unless-stopped`.
- **Tooling:**
  - Fiber v2 is kept on purpose (`docs/decisions.md`).
  - npm 11 blocks esbuild's postinstall, which is harmless.
