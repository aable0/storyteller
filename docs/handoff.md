# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 7: Contribution edits (2026-11-21).

**Next:** Phase 8: Author colours and book PDF.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is untracked and theirs, so leave it alone, and **stage files by explicit path** (`git add docs/handoff.md`, not `git add docs`): in Phase 7 a `git add docs` committed it by mistake and the commit had to be amended. Where the scratchpad disagrees with the README, the README wins.

## What Phase 7 built

**Chosen with the user** (recorded in `docs/decisions.md`):
- In a blind story, a pending request whose part leaves the window is **dropped**; the requester sees "dropped: that part is now hidden", without text.
- Edited parts get a small "(edited)" mark on the **story page only** (not the library or the public page).
- Editing happens in an **"Edit my parts"** mode on the story page.

**Defaults approved with the plan:** one pending request per part (a new one replaces it under a **new ID**, so a stale approve gets `edit_request_not_found`); text equal to the current text is refused (`edit_unchanged`); requests travel inside the story response (`editRequests`); the host sees pending requests, everyone else only their own latest request per part; removing a member **deletes** their pending requests; ending a story marks them `dropped`.

**Commits:**
1. **Storage** (`fbdbebb`): migration `00008_add_edit_requests.sql` (`contributions.edited_at`, `edit_requests` table, partial unique index `edit_requests_one_pending_key`). `internal/db/edits.go` has `EditContribution`, `DecideEditRequest`, `latestEditRequests`, `hideRequestText`, `hiddenTurns`, `dropHiddenRequests`. The blind rule is now one function, `blindHiddenCount` in `stories.go`, used by `applyBlindWindow` and the locked edit checks. `Story.EditRequests` is `json:"-"`.
2. **Endpoints** (`bb47c5f`): `POST /api/stories/:id/contributions/:turn/edit`, `POST /api/stories/:id/edit-requests/:requestId/approve|reject`. `editRequestsFor` in `handlers/edits.go` is the viewer filter, used by `storyResponse`. **New error codes** `contribution_not_found`, `not_your_contribution`, `edit_unchanged`, `edit_request_not_found` (in all four places).
3. **UI** (`6f3f9f6`): `TurnTextField.svelte` (extracted from `WriteTurn`, now shared), `EditParts.svelte`, `EditRequests.svelte`, `showEdited` on `StoryText`, `editStatusText` and `liveTurnError` in `lib/stories.ts`.
4. **Extra test** (`593a4fd`): a third member in a full story gets no requests.

**Blind-mode guards for edit text** (three, each caught by `TestEditRequestsNeverLeak` when disabled on its own):
- `dropHiddenRequests` in `AddContribution` (the only thing that moves the window);
- `hideRequestText` right after `applyBlindWindow` in `loadStory` (matters for approved requests, whose text *is* the hidden part);
- `editRequestsFor` (host: pending with text; others: their own).

**Tests:** `internal/db/edits_test.go` (flow, replace, rules, lock on finish, removal, blind drop, the text clearing on its own via direct SQL, CHECK rules) and `internal/handlers/edits_test.go` (flow, error codes and their order, limits, raw-body leak test).

**Verified in Chrome:**
- as Alice (host): approve, reject, the "N edit requests are waiting ↓" link, editing her own part (applies at once, "(edited)" marks), a half-typed edit surviving a Refresh;
- as Bob: sending a request from "Edit my parts", the approved / pending statuses, the blind "dropped" status with no text;
- Turkish at 390 px (iframe);
- writing a turn with the refactored field: Enter in a sentence story, Ctrl+Enter in a chars story, counter.

**Not clicked through:** the "rejected" status display (shown in the API and tests), the stale-approve refresh in the UI (covered by handler tests), the word-limit `<input>` variant of the field.

## Open items / manual steps

- **The backend was restarted by Claude** (running in the background with Phase 7 code; migration 8 is applied). If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB:** users `P3_Alice`, `P3_Bob`, `P3_Cem` (password `password123`), stories 1, 2 and 4–9 from before, plus:
  - story 11 "Phase 7 edits" (full, chars 200, Alice + Bob): edited parts, Bob's request on turn 4 still **pending**;
  - story 12 "Phase 7 blind edits" (blind, window 2, sentence): Bob's request on turn 2 was dropped.
- **Cleanup** (unchanged; edit requests go with their stories through `ON DELETE CASCADE`):
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, interface in English. To see a member's view, log in as `P3_Bob` with `fetch` to `/api/logout` and `/api/login` from the page, then switch back.

## Notes for Phase 8 (colours and PDF)

- **"Show who wrote what"** is a checkbox on the story page, hidden while "Edit my parts" is on (that list already names authors in `EditParts.svelte`). If colours replace the list view, decide whether `EditParts` gets the colours too.
- `StoryText.svelte` now takes `showEdited`; only the story page passes it. The library reader and the public page show no edit marks, and `editedAt` isn't in the public JSON (`publicPartJSON`). Keep the PDF without marks too.
- Colour per author should come from `authors` (the byline, includes removed writers), not `members`.

## Notes for Phase 9 (SSE) and Phase 11 (Web Push)

- Events say only *what* changed, never text; the page refetches through `GET /api/stories/:id`, so `applyBlindWindow`, `hideRequestText` and `editRequestsFor` stay the only filters.
- "An edit requested or applied" events: the actions are `EditContribution` and `DecideEditRequest` (handlers in `handlers/edits.go`). A dropped request (in `AddContribution`) and the end-of-story drop are other changes a requester might want to hear about. Notifications for edits must contain no text.
- The dashboard doesn't show pending requests for the host yet; only the story page does.

## Known limits (not fixed)

- **The skip guards the turn number, not the person.** If the host removes the turn holder in one tab, then confirms an old "Skip Bob's turn?" in a **second** tab, the next member is skipped. Fixing it would mean sending the expected `userId` with the skip.
- **Re-sending the same pending text makes a new request ID.** A member who reopens the edit box (prefilled with their pending proposal) and sends it unchanged replaces the request, so a host's open page gets "not found" on approve and refreshes. Harmless; a no-op when the text equals the pending proposal would avoid it.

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
  - Handler tests have `newPlayer`, `createStory`, `writeTurn`, `decodeStory`, `wantText` (in `blind_test.go`), and in `edits_test.go` `editPart`, `decide`, `getStory`, `decodeEdits`, `onlyRequest`, `requestOnTurn`.
  - DB tests have `write`, `skip`, `remove`, `join`, `positions`, `currentTurn`, `newBlindStory`, `visible`, and in `edits_test.go` `load`, `part`, `request`, `edit`, `requestStatus`.
  - `db.CreateStory` needs `Visibility` set (the CHECK rejects `""`); the handler fills in the default.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant in `handler.go`, `docs/api.md`, `errors.ts`, en+tr).
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
