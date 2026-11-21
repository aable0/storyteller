# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 2: i18n and app shell (2026-11-21).

**Next:** Phase 3: Core story loop.

## What Phase 2 built

**Backend: every response is JSON with a code**
- **One constructor for the app:** `routes.NewApp(cfg)` builds the whole app: the JSON `ErrorHandler`, the `recover` middleware, CORS, then the routes (`Setup`). `main.go` and the handler tests both use it.
  - New middleware goes in `NewApp`, and new routes go in `Setup`.
- **`handlers.ErrorHandler`** (`internal/handlers/errors.go`) handles what the handlers don't:
  - unknown path → 404 `not_found`;
  - wrong method → 405 `method_not_allowed`;
  - any other returned error or a panic → logged, then 500 `internal_error`.
- **Removed:** the plain-text `GET /test` endpoint.
- **More codes:** a body over 4 MB → 413 `body_too_large`, and any other 4xx Fiber raises itself → `bad_request` with the status kept. Note: `app.Test` can't send an over-limit body (it returns a Go error), so the test returns `fiber.ErrRequestEntityTooLarge` from a route instead; the real server was checked with curl.
- **Tests:** `errors_test.go` needs no DB. The full run with `TEST_DATABASE_URL` passes.

**Client: i18n with Paraglide JS v3**
- **Translations:** `client/messages/en.json` and `tr.json`, 46 keys.
  - Use them with `import { m } from '$lib/paraglide/messages'` → `m.key()`, or `m.key({ param })` for messages with parameters.
  - Keys are `snake_case` with an area prefix: `form_*`, `login_*`, `signup_*`, `nav_*`, `shell_*`, `dashboard_*`, `library_*`, `story_mock_*`, `error_*`.
- **Settings:** `client/project.inlang/settings.json` holds the locales. `paraglide.config.js` holds the output folder, the strategy and `outputStructure: 'locale-modules'`. That file is shared by the Vite plugin and the CLI, so keep the settings there, not in `vite.config.ts`.
- **Generated code:** `src/lib/paraglide/` is git-ignored.
  - `npm run check` runs `npm run i18n` (the CLI compile) first, because `svelte-check` doesn't run Vite plugins.
  - `npm run lint` also runs `scripts/check-messages.js`, which fails if the two files have different keys or an empty text.
- **Language choice:**
  - The order is the localStorage key `PARAGLIDE_LOCALE`, then the browser language (`tr-TR` → `tr`), then English. There's no locale in URLs.
  - `setLocale()` reloads the page.
  - The first detected language is saved too, so the browser language only counts on a device's first visit.
  - `<html lang>` follows the locale; it's set in the root `+layout.svelte`.
- **Errors:** `errorMessage(code)` in `src/lib/errors.ts` maps each API code to an `error_*` message. The forms keep the **code** in state.
- **Tab titles:** `pageTitle(name)` in `src/lib/title.ts` builds the tab title, used in `<svelte:head>`.
- **Language switcher:** `src/components/LanguageSwitcher.svelte` shows the language names untranslated ("English", "Türkçe"). It's in the app shell and in the new `(auth)/+layout.svelte`, so it can be used before logging in.

**App shell** (`src/routes/(app)/+layout.svelte`)
- **Header:**
  - brand;
  - nav links Dashboard `/` and Library `/library`, with the current one marked `aria-current="page"`;
  - a user area with "Signed in as …", the language switcher and Log out.
  - On phones the user area wraps to a second row.
- **Content:** pages render inside the shell's centered `<main>`, so they shouldn't add their own page-level padding or min-height.
- **Pages:** the Dashboard (`/`) and Library (`/library`) have empty states. `/tellStory` is still the mockup, now translated, and the Dashboard links to it.
- New button style `.btn-secondary` (in `app.css`).

**Verified in Chrome**, in both languages:
- switching language while logged out, with `redirectTo` kept;
- the choice persisting across reloads;
- the Turkish login and password-mismatch errors;
- signup into the Turkish shell;
- nav and active state;
- switching back to English inside the shell;
- the phone width (390px) wrapping;
- logout to `/login`;
- `/library` redirecting to login when logged out;
- browser-language matching: `tr-TR` → `tr`, and `de` → English fallback.

## Open items / manual steps

- **Password manager overlay:** right after **signing up** in Chrome, an **invisible Bitwarden notification overlay** (`<bit-notification-bar-root>`, its "save login?" prompt) blocked clicks in a vertical strip around x≈800–1000 px. The strip ran down most of the page and survived several full page loads in that tab. On a desktop-width window, Log out was inside it, so clicking it did nothing (`button.click()` from JS worked, so our code is fine). After a plain **login** in a fresh tab there was no overlay, and real clicks on Log out worked. If buttons on the right ever seem dead right after signing up, answer or dismiss the Bitwarden prompt, or open a new tab. Moving Log out would only help if this also happens to friends.
- **Not re-tested:** a real click on Log out at phone width (390px). The window resize didn't apply on the second run; on the first run the button was visibly on its own second row.
- **Test accounts in the dev DB:** `curl_25031`, `Browser_Tester` (Phase 1) and `Phase2_Tester` (Phase 2). Delete them if you like:
  `docker compose exec db psql -U storyteller -c "DELETE FROM users WHERE lower(username) IN ('curl_25031','browser_tester','phase2_tester');"`
- **Still open, decide before Phase 3 or 4:** logins last **24 hours** with no renewal, while turns may be days apart, so friends will log in almost every visit. The options are a longer lifetime (e.g. 30 days) or sliding renewal in `RequireAuth`.
- **Phase 5 hosting constraint (unchanged):** the cookie is `SameSite=Strict`, so the client and API must share a registrable domain. See `docs/decisions.md`.
- **Network on first run:** the first `npm run dev`/`check` downloads the inlang plugins from jsDelivr (cached in `client/project.inlang/cache/`, git-ignored). Phase 5 CI will need network access for this, or the cache.

## Notes and pitfalls for Phase 3

- **Every new string goes in both `en.json` and `tr.json`**, and `npm run lint` enforces it. A sentence that contains a link should be a full sentence plus a separate link text, not English fragments glued together, because Turkish word order differs.
- **Every new API error code** needs:
  - a constant in `handler.go`;
  - a row in `docs/api.md`;
  - an entry in `src/lib/errors.ts`;
  - an `error_<code>` message in both locale files.
- **Contribution-limit labels** ("one word / one sentence / N characters") and story statuses need translating. Paraglide supports parameters, and plural variants where needed (see the Phase 4 note below).
- **Protecting story routes:** `api.Group("/stories", h.RequireAuth)` inside `Setup`.
- **Expired logins mid-session (from Phase 1):** `session.user` stays set until a reload, and `api()` treats a 401 `unauthenticated` like any other error. Once story endpoints are protected, handle `unauthenticated` centrally: clear `session.user` and go to `loginUrl(current path)`.
- **Invite links:** the join page must live under `src/routes/(app)/`, so the guard sends logged-out visitors through login or signup and back via `redirectTo`. The links between login and signup keep `redirectTo`.
- **Test usernames:** tests that register through the API must use `testdb.UniqueUsername()`. `UniqueName()` is too long for the 20-character limit, but it's fine for direct `db.CreateUser` inserts.
- **The `/tellStory` mockup** becomes the real story page. Its `story_mock_*` keys can be renamed or removed then, and so can the Dashboard's `dashboard_preview_link`.
- **For Phase 4:** "N stories waiting" needs a plural message. Paraglide's inlang message format supports `declarations`/`selectors`/`match` with `plural`. Check the Paraglide docs (variants) when writing it.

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
