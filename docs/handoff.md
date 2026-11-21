# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 5: Host turn controls (2026-11-21).

**Next:** Phase 6: Blind mode.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is untracked and theirs, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 5 built

**Decisions made with the user** (details in `docs/decisions.md`):
- Skip and remove work on **active stories only**.
- A blocked person who opens the invite link gets a **clear message** (`join_blocked`), not "no such link".

**Defaults, approved with the plan:**
- a block can't be undone yet;
- removing the turn holder passes the turn on **without** recording a skip;
- a removed member who never wrote anything is left out of the byline.

**Commits:**
1. **Gap-safe turn order** (`cba7f68`):
   - `advanceTurn(ctx, tx, storyID, from)` passes the turn to the lowest member position above `from`, wrapping round to the lowest overall. Invariant: `turn_position` always points at a current member.
   - Joins insert at `MAX(position) + 1`.
   - `Story.NextTurn` (`MAX(turn_number) + 1`, loaded in `loadStory`'s transaction) replaces `len(Contributions) + 1`.
2. **Skip** (`475dc5a`):
   - Migration `00005_add_skips.sql` adds `contributions.skipped`. `text` is now **nullable**, with the CHECK `skipped = (text IS NULL)`.
   - `db.SkipTurn` inserts a skip row (author = the member whose turn it was), then calls `advanceTurn`.
   - `POST /api/stories/:id/skip {turn}` 🔒, host only.
   - Client: `stories/[id]/SkipTurn.svelte`, an inline confirm naming the person. It closes by itself if the turn number moves on.
   - The `turn_taken` text now says "written or skipped".
3. **Remove** (`949a730`):
   - Migration `00006_add_story_blocks.sql` adds `story_blocks (story_id, user_id, blocked_at)`.
   - `db.RemoveMember` **deletes** the `story_members` row (adding a block row if asked) and passes the turn if they held it.
   - `JoinByInvite` → `ErrJoinBlocked`.
   - `POST /api/stories/:id/members/:userId/remove {block}` 🔒; `block` is required.
   - **New error codes** (in all four places): `member_not_found` 404, `cannot_remove_host` 400, `join_blocked` 403.
   - **New `authors` field** (the byline) on the member story **and** the public story: the current members, then removed users who wrote a turn. `StoryReader.svelte` uses it instead of `members`.
   - Client: `stories/[id]/Members.svelte` (the member list, extracted from the page) holds the Remove panel (allow rejoining is the default; block is the other option).
     - The list is numbered by index, not `position`.
     - `WriteTurn` now refreshes on `story_not_found`.
     - The page's `canEnd` was renamed `isActiveHost`.
4. **Client architecture notes** (`aeb72e6`).

**Tests:**
- **db:**
  - gaps in the middle and before the last position;
  - a join after a gap;
  - skip: others, own, stale, double, non-host, finished, and the CHECK;
  - remove: the turn holder vs. others, loss of access (including a finished story's library and sharing), rejoin, block (also after the end), the rules, and a mixed sequence of removals, rejoins and skips;
  - `authors`.
- **handlers:** the skip and remove endpoints, the blocked join, `authors` on the public endpoint, and the new routes in the "needs login" list.

**Verified in Chrome** (English and Turkish), on story 8 "Phase 5 host test":
- skipped Bob's turn, then the host's own;
- Bob's stale submit got `turn_taken`;
- removed Bob while it was his turn: the turn went to Cem, and the list read 1, 2;
- Bob got a 404 and the story left his list; he rejoined at the end;
- removed and blocked Cem: Cem's text stayed under their name in "who wrote what";
- as Cem: the join page showed the blocked message (also in Turkish), the story page showed not-found, and the story wasn't in the library;
- the library and public bylines both list "P3_Alice, P3_Bob, and P3_Cem";
- the Turkish confirm texts on story 6 (opened, not confirmed);
- **390 px** (iframe): the remove panel and the skip confirm fit.

**Not clicked through:**
- a member removed while their story page is open (it relies on the next poll returning `story_not_found`);
- the `member_not_found` / `cannot_remove_host` messages in the UI (covered by handler tests).

## Open items / manual steps

- **The backend was restarted by Claude again** (it's running in the background with Phase 5 code). If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB:** everything from before (users `P3_Alice`, `P3_Bob`, `P3_Cem`, password `password123`; stories 1, 2, 4–7), plus:
  - story 8 "Phase 5 host test": finished and shared (`/read/YRJLjSlM3f6yDc6pDnaxnQ`). `P3_Cem` was removed and **blocked**, and Bob was removed and rejoined. It has two skip rows.
  - In story 6, the Remove and Skip panels were opened but **not confirmed**. Nothing changed there.
- **Cleanup has to change:** a removed user can now have contributions or a block row in a story they're no longer a member of. So the old "delete stories by membership" cleanup can miss stories, and then `DELETE FROM users` fails on the foreign keys. Use this instead:
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, with the interface in English.

## Notes for Phase 6 (blind mode)

- **Filter skips:** every query that reads story text must have `NOT skipped`. Skip rows have `text` NULL, so a query that forgets the filter fails when it scans into a `string`. That's on purpose (loud, not silent).
- **Turn numbers have gaps** (skips use up numbers). So "the last *N* written contributions" has to count rows (`ORDER BY turn_number DESC LIMIT N` over `NOT skipped`), not subtract from turn numbers.
- **`NextTurn` counts skips:** keep loading it from all rows, not from the visible window.
- **`authors` comes from `Contributions`:** `bylineAuthors(s.Members, s.Contributions)` runs in `loadStory`. If blind mode trims `Contributions` for an active story, build `authors` from the **full** list first (or only show the byline on finished stories, where nothing is hidden), so a removed writer doesn't vanish from it.
- **One filtering place:** `loadStory` serves both the member load and the shared load. A good spot for the blind window is `GetStoryForMember` (active stories only). Finished stories are never blind.
- **Hidden text must never leave the API.** `AddContribution`'s response only echoes the writer's own text, so it's fine.

## Notes for Phase 7 (edits)

- **Dropping pending requests:** they must go when the requester is removed. `db.RemoveMember` is the place, in the same transaction.
- **Skip rows can't be edited:** `text` is NULL and the turn isn't shown.

## Known limit (not fixed)

- **The skip guards the turn number, not the person.** If the host removes the turn holder in one tab, then confirms an old "Skip Bob's turn?" in a **second** tab, the next member is skipped, because the turn number didn't change. In a single tab the confirm text updates to the new holder's name. Fixing it would mean sending the expected `userId` with the skip. It isn't worth it for one host and a friend group, unless it actually happens.

## Notes for Phase 10 (Deploy)

Unchanged from Phase 4:
- **Static adapter (SPA fallback):** with `adapter-static`, every route (`/stories/7`, `/library/5`, and especially the public `/read/<token>`, which people open cold from a chat message) must fall back to `index.html` (the `fallback` option).
- **Links use the client's origin:** invite and share links are built from `page.url.origin`, so links copied in development point at `localhost`.
- **Cookie:** it's `SameSite=Strict`, so the client and API must share a registrable domain.
- **Polling load:** about 2 small requests every 20 s per visible dashboard or story tab.
- **CI candidates:** `go vet`, `go test` with a Postgres service (`TEST_DATABASE_URL`), `npm run check`, `npm run lint`.
- **Phone width on this machine:** `resize_window` does nothing here. Inject a fixed 390 px same-origin `<iframe>` of the page instead.
- **Killing the backend from a script:** `pgrep -f`/`pkill -f` can kill the calling shell. Kill by port (the command above).
- **Restart after backend edits:** a running backend picks up neither code changes nor new migrations.

## Unchanged from before

- **Tests:**
  - Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows (`dropMember` in `stories_test.go` deletes one membership row to make a gap, on its own test story).
  - Handler tests have `newPlayer`, `createStory`, `writeTurn` and `decodeStory`.
  - DB tests have `write`, `skip`, `remove`, `join`, `positions` and `currentTurn`.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant, `docs/api.md`, `errors.ts`, en+tr).
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
