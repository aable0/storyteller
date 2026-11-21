# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 3: Core story loop (2026-11-21).

**Next:** Phase 4: Dashboard and library.

## What Phase 3 built

**Decisions made with the user** (details in `docs/decisions.md`):
- **Logins last 30 days**, fixed, with no renewal (`tokenLifetime` in `auth.go`).
- **Turn rule:** whose turn it is is *stored* on the story (`stories.turn_position`). Someone who joins goes to the end of the order and never takes a turn another member was already shown. Example: A, B and C have written, so A is up; D joins; A still writes next, and D writes after C.

**Database** (migration `00003_create_stories.sql`, `internal/db/stories.go`)
- **Tables:** `stories`, `story_members` (position 1 = host, then join order) and `contributions` (unique `(story_id, turn_number)`).
- **Named CHECK constraints** guard the limit type, `limit_chars` (10–2000, set only for `chars`), the status, and `finished_at`.
- **Functions:** `CreateStory`, `ListStoriesForUser`, `GetStoryForMember` (one read-only REPEATABLE READ transaction), `JoinByInvite`, `AddContribution`, `EndStory`, and `Story.CurrentTurn()`.
- **Serialized writes:** every write locks the story row first (`lockStory`: `SELECT … FOR UPDATE`).
- **Turn number from the client:** the client sends the turn number it's writing for, and a mismatch is `ErrTurnTaken`. This catches double submits, even for a host alone in a story.
- **No cascade from users:** references to `users` don't cascade, so deleting a user who is in a story fails (see "Open items").

**API** (all 🔒, documented in `docs/api.md`)
- `POST/GET /api/stories`, `GET /api/stories/:id`, `POST /api/stories/:id/contributions`, `POST /api/stories/:id/end`, `POST /api/invites/:token/join`.
- 12 new error codes, from `invalid_title` to `not_host`. The planned `invalid_story_id` was dropped: a non-numeric ID is answered with `story_not_found`, since no story has that ID. Each has the constant, the docs row, the `errors.ts` entry, and en/tr messages.
- **Non-members get `story_not_found`**, the same as for a missing story.
- **The invite token goes to the host only**, and only while the story is active.
- **Limits:**
  - *word*: no whitespace inside, ≤ 50 characters;
  - *sentence*: soft. No line breaks, ≤ 300 characters; several sentences are accepted;
  - *chars*: strict, ≤ N.

  All lengths count runes (characters), not bytes.

**Client**
- **Pages:**
  - `/stories/new`: create form.
  - `/stories/[id]`: the text as prose, or a "who wrote what" view; the turn order with the current turn highlighted; the writing box (`WriteTurn.svelte`) on your turn; the host's invite link with Copy, and a two-step End story; a finished banner; Refresh.
  - `/join/[token]`: joins in `onMount`, then replaces itself with the story page.
- **Dashboard:** "Start a story" and a **plain** "My stories" list. Phase 4 adds badges and counts.
- **`/tellStory` is gone**, along with its `story_mock_*` keys and `dashboard_preview_link`.
- **Lost logins mid-session** are now handled centrally: `onUnauthenticated` in `api.ts`, registered by `session.svelte.ts`. Any API call (except `/api/me`) answering `unauthenticated` clears the session and goes to `/login?redirectTo=<current page>`.
- **`src/lib/stories.ts`:** the API types, `limitLabel`, `statusLabel`, `charCount` (code points), and `checkTurn` / `maxTurnLength`. These two are a **copy of the server's rules** in `validateContribution`: change both together.
- **Load functions** for data pages `await parent()` first, so the login guard runs before the data request.
- **New CSS class:** `.badge`.

**`/code-review` fixes** (after the phase, one commit):
- the Enter shortcut could send a turn twice;
- after a lost login, the redirect now uses the page being navigated to;
- a failed End story now refreshes the page;
- the client's whitespace rules now match Go's exactly;
- the join page now reacts to a new token;
- stale `/tellStory` comments are gone;
- the server now reports "finished / turn taken / not your turn" before text-limit errors.

These are covered by tests and `npm run check`, but weren't clicked through in a browser.

**Verified in Chrome** (Turkish and English):
- Story creation, with a Turkish title and a 50-character limit. The counter counts an emoji as one character, and over-limit text blocks sending.
- The live one-word error.
- Logged-out invite link → **login** → back to join → member. The same via **signup**.
- The host's Copy button.
- Joiner order, and the turn rule: the host kept the turn after someone joined.
- A stale page sending an already-written turn → `turn_taken`, the page refreshes and the text is kept.
- A cookie deleted mid-session → login → back to the story.
- End story in two steps in a phone-sized window (about 390–460 px wide; the exact width wasn't measured) → finished banner, no writing box.
- Unknown invite link → error page. A non-member joining a finished story → `story_finished`.
- Logging out with a **real click works again** now that the password manager is disabled.

## Open items / manual steps

- **Test data in the dev DB:**
  - users `P3_Alice`, `P3_Bob`, `P3_Cem` (password `password123`), and stories 1 and 2;
  - from earlier phases: `curl_25031`, `Browser_Tester`, `Phase2_Tester`.

  Users who are in a story can't be deleted until their stories are (no cascade, on purpose). To clean up:
  ```sh
  docker compose exec db psql -U storyteller -c "
    DELETE FROM stories WHERE id IN (SELECT m.story_id FROM story_members m JOIN users u ON u.id = m.user_id
      WHERE lower(u.username) IN ('p3_alice','p3_bob','p3_cem'));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Still not re-tested (from Phase 2):** a real click on Log out at phone width. Log out was clicked for real at desktop width this phase, and other buttons were clicked at phone width, but not Log out itself.
- **The cleanup command above** was dry-run inside `BEGIN … ROLLBACK` (it deleted 2 stories and 6 users), so it works as written.
- **Backend down = sent to login:** if the backend is unreachable, the `(app)` guard sends you to the login page. `loadSession` gets a `network_error`, leaves `session.user` null, and the guard redirects. This is Phase 1 behaviour, noticed this phase while restarting the server. It's harmless but misleading; Phase 4's "loading states" polish could show a "can't reach the server" message instead.
- **Restarting during development:** a running backend doesn't pick up code changes. Restart `go run ./cmd/main.go` after backend edits, or new routes answer `not_found`.
- **Password manager:** the user has disabled it, so the Bitwarden overlay problem from Phase 2 shouldn't come back. If it's re-enabled and buttons seem dead right after a signup, that's the cause.
- **Phase 5 hosting constraint (unchanged):** the cookie is `SameSite=Strict`, so the client and API must share a registrable domain. See `docs/decisions.md`.

## Notes and pitfalls for Phase 4

- **"Your turn" badges:** `GET /api/stories` returns only `id`, `title`, `status`, `createdAt`. For badges, add the turn holder to `ListStoriesForUser`: join `story_members` on `position = stories.turn_position`, and use `null` when finished. Then count the active stories where it's you.
- **"N stories waiting" needs a plural message.** Paraglide's inlang message format supports `declarations` / `selectors` / `match` with `plural`. Check the Paraglide docs (variants).
- **Auto-refresh (new roadmap item, chosen with the user):**
  - Refetch on returning to the tab (`visibilitychange`), and poll about every 20 s while it's visible: `invalidateAll()` on the story page and the dashboard. No polling in hidden tabs, and none while a turn is being sent.
  - The writing box keeps its text across refreshes as long as it's still your turn (`WriteTurn` stays mounted).
  - Show "your turn" in the tab title.
  - Real-time (SSE preferred over WebSockets) is planned for later; don't build it in Phase 4. See `docs/decisions.md`.
- **Public share link:** give it **its own token** column (new migration). Never reuse `invite_token`: anyone holding a read link must not be able to join, and the invite token is hidden once a story finishes. The public endpoint must be outside `RequireAuth`, and the page outside `(app)/`, e.g. a new route group or a top-level route.
- **Library:** finished stories you're a member of. `ListStoriesForUser` already returns the status. The reading view can reuse the prose rendering from `stories/[id]/+page.svelte`. Note how its whitespace works: `whitespace-pre-wrap` is on each span, not the `<p>`.
- **The story page loads the whole story** (all contributions) on every view and every write (`AddContribution` loads it for the limit check). That's fine for a friend group; only revisit it if stories get very long.
- **Every new string goes in both locale files**, and every new API error code in four places (constant, `docs/api.md`, `errors.ts`, en+tr). `npm run lint` checks that the keys match.
- **Tests:** tests that register through the API use `testdb.UniqueUsername()`. Handler tests can use `newPlayer(t)` (user + cookie), `createStory`, `writeTurn` and `decodeStory` from `stories_test.go`.
- **Editing locale files:** they're grouped by blank lines per area (`story_*`, `story_new_*`, `join_*`, `error_*`). Keep that when adding keys.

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
  - The first `npm run dev` / `check` downloads the inlang plugins (cached in `client/project.inlang/cache/`).
