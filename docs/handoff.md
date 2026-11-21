# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 6: Blind mode (2026-11-21).

**Next:** Phase 7: Contribution edits.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is untracked and theirs, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 6 built

**Defaults approved with the plan** (recorded in `docs/decisions.md`):
- members get `hiddenCount`;
- `visibility` is optional in the API and defaults to `full`;
- the create form's default window is 3;
- "Show who wrote what" works on the visible parts;
- the public share page is unchanged.

**Commits:**
1. **Visibility mode stored at creation** (`24774c1`):
   - Migration `00007_add_visibility.sql` adds `stories.visibility` (`full`/`blind`, default `full`) and `stories.blind_window` (1–10, set only for blind), with CHECKs `stories_visibility_check` and `stories_blind_window_check`.
   - `validateStoryInput` defaults `visibility` to `full` and checks the window.
   - **New error code** `invalid_visibility` (400), in all four places.
   - There's no endpoint that changes the mode, which is how it's "locked".
2. **The blind window** (`0446dce`):
   - `applyBlindWindow(&s)` is the **last step of `loadStory`**, after `NextTurn` and `bylineAuthors` are built from the full list.
   - In an active blind story it keeps the last `blind_window` written turns and sets `Story.HiddenCount` (`hiddenCount` in the JSON).
   - It **fails closed**: a blind story without a window hides everything.
   - Finished stories are never trimmed.
3. **UI** (`acd478e`):
   - The create form has a second fieldset: Full or Blind, with a number field.
   - While a blind story is active, the story page shows "Blind: everyone sees the last N parts" in the header, a 🙈 note, and "… N earlier parts are hidden" at the top of the text. Once finished, none of these show (the whole text does). The 🙈 and … are `aria-hidden` decoration, like ⁂ and ❦ in the reader.
   - README "How it works" now describes the mode.

**Tests:**
- **db:**
  - the window with skips interleaved and trailing;
  - the same window for the host, members and a newcomer;
  - a removed writer whose text is all hidden stays in `Authors`;
  - `NextTurn` still counts skips;
  - after the end, everything shows (member and share link);
  - a window that isn't full yet, and a full story that's never trimmed;
  - the CHECK rules.
- **handlers:** `blind_test.go` checks **raw response bodies** for marker texts:
  - GET as the host, a member and a newcomer;
  - the skip, write and remove responses;
  - the end response, the library GET and the share link (all markers present).
  - Disabling `applyBlindWindow` makes it report 13 leaks, so it does catch them.

**Verified in Chrome** (as `P3_Alice`, alone in the story):
- created story 9 "Phase 6 blind test" (blind, window 2) through the form;
- wrote turns 1, 2, 4 and 5, with turn 3 skipped, through `fetch` from the page;
- the page and the raw GET showed only turns 4 and 5, with "2 earlier parts hidden";
- the same in Turkish, and the create form and story page at 390 px (iframe);
- after ending it, the library shows all four parts.

**Not clicked through:** other members' views in the browser (covered by the db and handler tests).

## Open items / manual steps

- **The backend was restarted by Claude** (running in the background with Phase 6 code; migration 7 is applied). If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB:** everything from before (users `P3_Alice`, `P3_Bob`, `P3_Cem`, password `password123`; stories 1, 2 and 4–8; see git history of this file for details), plus story 9 "Phase 6 blind test" (blind, window 2, finished, only Alice).
- **Cleanup** (unchanged from Phase 5; it covers removed users' contributions and blocks):
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`. The interface is in English.

## Notes for Phase 7 (edits)

- **Only visible contributions can be edited** (README). The visible set is whatever `loadStory` returns: an edit check can load the story with `GetStoryForMember` and look for the turn in `s.Contributions`. Don't write a second "last N" query that could disagree with `applyBlindWindow`.
- **The open question from the README:** a pending request whose contribution drops out of view before the host answers. The host must not see hidden text, and **neither the original nor the proposed text** may reach the host. Settle this in the plan with the user. Options: drop the request when its turn leaves the window, or keep it and show the host a "hidden" placeholder.
- **Edit requests carry text.** Any new endpoint that returns request text is a new path out of the API, so it needs its own blind check and a raw-body marker test like `blind_test.go`.
- **Dropping pending requests:** when the requester is removed (`db.RemoveMember`, same transaction) and when the story ends (`db.EndStory`).
- **Skip rows can't be edited:** `text` is NULL and the turn isn't shown.
- **Edits must pass the story's limit:** reuse `validateContribution`.

## Notes for Phase 9 (SSE)

- Events say only *what* changed, never text; the page refetches through `GET /api/stories/:id`, so `applyBlindWindow` stays the only filter.

## Known limit (not fixed)

- **The skip guards the turn number, not the person.** If the host removes the turn holder in one tab, then confirms an old "Skip Bob's turn?" in a **second** tab, the next member is skipped, because the turn number didn't change. Fixing it would mean sending the expected `userId` with the skip. Not worth it unless it actually happens.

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
  - Handler tests have `newPlayer`, `createStory`, `writeTurn`, `decodeStory` and (in `blind_test.go`) `wantText`.
  - DB tests have `write`, `skip`, `remove`, `join`, `positions`, `currentTurn`, `newBlindStory` and `visible`.
  - `db.CreateStory` needs `Visibility` set (the CHECK rejects `""`); the handler fills in the default.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant in `handler.go`, `docs/api.md`, `errors.ts`, en+tr).
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
