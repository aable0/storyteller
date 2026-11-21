# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 9: Live updates (SSE) (2026-11-22).

**Next:** Phase 10: UI/UX foundation (design system and app shell). The roadmap changed after Phase 9: two UI phases (10–11) come before Deploy (now 12) and Web Push (now 13). See the last entry in `docs/decisions.md`.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 9 built

**Chosen with the user** (recorded in `docs/decisions.md`):
- **The stream closes while the tab is hidden.** Over HTTP/1.1 a browser allows only ~6 connections per server, so background tabs holding streams could stall the app. The cost: a background tab's title doesn't flip to "✍ Your turn" (Phase 13's push covers that).

**Commits:**
1. **Backend** (`c825207`):
   - New package `backend/internal/live`:
     - `Hub` with `Subscribe(userID)`, `Publish(Event, userIDs...)` and `Serve(w, userID)`;
     - `Event` is only `{storyId, kind}`, so no text can leak;
     - the 8 kinds: `turn_written`, `turn_skipped`, `member_joined`, `member_removed`, `edit_requested`, `edit_applied`, `edit_rejected`, `story_finished`.
     - `Serve` writes `retry: 5000` and `: connected` first, then `data: {json}` per event and `: ping` every 25 s. A failed write means the client left: it unsubscribes.
     - `Serve` **recovers its own panics**, because fasthttp runs it in a separate goroutine outside Fiber's `recover`.
   - `GET /api/events` (`handlers/events.go`, behind `RequireAuth`).
   - The handlers publish **after** the action is committed, with `notifyMembers` (all current members, plus the removed user for `member_removed`) or `notifyUsers` (`edit_requested` and `edit_rejected` go to the host and the requester only). Recipients are listed in `docs/api.md`.
   - Wiring: `routes.NewApp(cfg, hub)`, `handlers.New(cfg, hub)`, and `main.go` makes one `live.NewHub()`.
   - DB:
     - new `db.MemberIDs`;
     - `db.DecideEditRequest` now also returns the requester's ID.
2. **Client** (`ac6489b`):
   - `client/src/lib/liveUpdates.svelte.ts`: `liveUpdates()` (called by the `(app)` layout) and `onLiveUpdate(fn)`.
     - One `EventSource` per visible tab, closed when the tab is hidden.
     - Listeners are called on every event **and every (re)connection**.
     - After a permanent failure (e.g. a 401) it retries after 30 s.
   - `autoRefresh.svelte.ts` refetches on any live update.
     - If the page is busy (`paused()`), or a refresh is already running, the update is kept (`wanted`) and runs right after.
     - The 20 s polling and the refresh-on-return are unchanged.
   - No new UI strings or error codes.
3. **Disconnect test** (`d7fd129`): `TestEventStream` checks that a closed connection is dropped from the hub (see Tests).
4. **Code review fixes** (chosen by the user):
   - the story page's `refresh()` now resets `refreshing` in a `finally`. Before, one failed `invalidateAll()` would have stopped polling **and** live updates on that page until a reload;
   - **the story page starts fresh for another story.** SvelteKit reuses the page between `/stories/A` and `/stories/B`, and an open "Yes, end it", "Remove Bob?", skip confirmation or edit box carried over to the next story. Reproduced in Chrome before the fix (story 11 → 12 via an in-page link), and gone after it, both ways (link and Back). Fix: `{#key story.id}` around the page body, plus an `$effect.pre` that resets the page's own state.

**Tests:**
- `internal/live/hub_test.go` (no DB): routing per user, dedup, unsubscribe, a full buffer never blocks, the exact SSE lines, heartbeats, and a closed client noticed with and without events.
- **A closed tab is unsubscribed through fasthttp too:** `TestEventStream` closes its connection and waits (up to 2 s) for `hub.Streams(user)` to drop to 0. A mutation check (removing the unsubscribe) made it fail, so it really guards this. This matters because every tab hide closes a stream.
- `internal/handlers/events_test.go`:
  - every action's recipients, and that failed actions send nothing;
  - `TestEventStream`: a **real listener** (`app.Listener` on `127.0.0.1:0`) checking the headers, CORS, and the exact `data:` line in a blind story.
  - **Never** request an authenticated `/api/events` through `send`/`app.Test`: it waits forever for the stream to end.
- `TestMemberIDs`, and the requester ID in the DB edit tests.

**Verified in Chrome** (as `P3_Alice`, with Bob acting through `curl`):
- story 11: Bob's edit request appeared within milliseconds, and Alice's half-typed turn stayed;
- dashboard: Alice's own turn sent from curl removed the badge, the nav count and the "(1)" in the title at once;
- hidden → stream closed, visible → reopened + refresh. This was **simulated** (overriding `document.visibilityState`), because the test tabs were in separate windows and never became hidden.
- backend stopped: the stale note appeared. Restarted: the browser reconnected by itself (5 s retry), and the reconnection triggered a refresh.

**Not clicked through in the browser:** a removed member's page turning into "not found" live (it's covered by the Go tests), and two real browser sessions side by side.

## Open items / manual steps

- **The backend was restarted by Claude** and runs in the background with Phase 9 code. If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB:**
  - users `P3_Alice`, `P3_Bob`, `P3_Cem` (password `password123`), and stories 1–12;
  - story 5 is finished and shared (token `4MwVcInqusBmjeL9V_qHSQ`), handy for the reader and PDF;
  - story 11 is active. Phase 9 added turns 14–16 there, so it's **Alice's turn 17**. Bob has two pending edit requests: turn 4 (old) and turn 14 (new).
- **Cleanup** (unchanged):
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, interface in English. Acting as another user is easiest with `curl` and a cookie jar: `curl -c bob.jar -H 'Content-Type: application/json' -d '{"username":"P3_Bob","password":"password123"}' localhost:3000/api/login`, then `-b bob.jar` on each call. Keep the jars in the scratchpad, not the repo.
- **`/code-review` for Phase 9 was run.** The user chose to fix two findings (see commit 4 above). It also listed "a stream outlives its login" and "returning to a tab fetches twice", which are already under known limits, and one more that was left alone (below).
- **From Phase 8, still open:** an actual PDF download hasn't been clicked through in Chrome (it saves a file to Downloads). Click "Download PDF" on `/library/5` once to see the file in a real viewer.

## Code review findings in older code (not fixed, waiting for the user)

The user chose to leave these; ask before fixing them.
- **From the Phase 9 review:** **The PDF drop cap can be only punctuation** (`internal/pdf/layout.go`, `splitDropCap`). A story starting with "— Hello" gets a large "—" as the cap, and "Hello" starts in body size. The web reader's `::first-letter` would include the next letter. Possible fix: no drop cap when the first word is only punctuation.

From the Phase 8 `/code-review`, in Phase 5/7 code:
- **A pending edit request can't be withdrawn** (`db/edits.go`, `handlers/edits.go`). Typing the original text back gives `edit_unchanged`, and the old proposal stays pending. Possible fix: that case deletes the pending request (a design decision).
- **"Edit requests (0)"** (`EditRequests.svelte`): after a failed approve/reject whose request is gone after the refresh, the heading shows with an empty list.
- **Switching the edit box to another part drops its text** (`EditParts.svelte`, `open()`).

## Known limits (not fixed)

- **Live updates:**
  - **A stream outlives its login.** The login is checked when the stream opens. A logout in another tab, or the 30-day JWT expiring, doesn't close it until the tab hides, reloads or leaves the app. It only carries `{storyId, kind}`, and every refetch checks the login.
  - **Extra refetches:** the tab that did an action also gets its own event, so it refetches once more after its own refresh. Coming back to a tab refreshes twice (visibility + the reconnection). A refetch is two small requests.
  - **The tab title doesn't change in a hidden tab** (the user's choice, see above).
  - **Single server only:** the hub is in memory.
- **The PDF date is UTC.** For readers in Turkey (UTC+3), a story finished between 00:00 and 03:00 local time shows the previous day in the PDF.
- **The PDF drops anything outside Latin, Greek and Cyrillic** (emoji, CJK, Arabic, Hebrew…).
- **Removing a member renumbers and recolours** the authors listed after them.
- **The skip guards the turn number, not the person** (from Phase 5/7). A stale "Skip Bob's turn?" in a second tab after a removal skips the next member.
- **Re-sending the same pending edit text makes a new request ID** (from Phase 7). It's harmless.

## Notes for Phase 10 (UI/UX foundation)

- **Chosen with the user before the phase:**
  - visuals **and** UX (layouts and flows may change);
  - **mockups first:** 2–3 contrasting directions of the story page on a phone, then the user picks;
  - light/dark is decided from the mockups;
  - two phases: Phase 10 = audit, direction, tokens, fonts, `src/components/ui/`, app shell, login/signup; Phase 11 = every other page.
- **Tools:** the `frontend-design` skill (design direction guidance) is available; load it when starting the direction work. Mockups can be static HTML pages (a file in the scratchpad opened in Chrome, or a published artifact) so nothing in `client/` changes before the direction is picked.
- **Audit tips:**
  - Phone width on this machine: `resize_window` does nothing. Inject a fixed 390 px same-origin `<iframe>` of the page instead.
  - Turkish strings are often longer; check both languages (the language menu in the header).
  - Pages worth seeing in each state: dashboard (with and without stories), story 11 (host view, your turn, pending edit requests, "Edit my parts", colours on), story 12 (blind), `/library/5` and its public page `/read/4MwVcInqusBmjeL9V_qHSQ`, `/stories/new`, login, signup, an unknown story (error).
- **Constraints to keep:**
  - **Tailwind 3 drops class names built at runtime**: write full class names (see `authorColours.ts`). Tokens belong in `tailwind.config.ts`.
  - **The author colours** (`authorColours.ts`) were contrast-checked against `gray-950`, `blue-950` and the reader's `amber-50` (ratios in `decisions.md`). New backgrounds mean re-checking, and colour must stay not the only cue (the numbers).
  - **The book PDF matches the reader** (Phase 8 rule). If the reader's look changes in Phase 11, `internal/pdf` follows, or `decisions.md` says why not.
  - **Every UI string** goes in `en.json` and `tr.json`; `npm run lint` checks the keys match.
  - **Story page behaviour** must survive the rebuild (Phase 11): the `TurnDraft` in the page, `bind:busy` on each action component (it pauses `autoRefresh`), `{#key story.id}` around the body, the inline two-step confirmations (no `confirm()`), and the `stale` note from the load functions.
  - **No SSR** (`ssr = false`), so fonts and CSS load in the browser; self-hosted fonts go in `client/static/` or are imported through Vite.
- **Phase 11** will need the same audit list, so keep it in the repo (e.g. `docs/ui-audit.md`).

## Notes for Phase 12 (Deploy)

- **SSE through the proxy** (the README's Phase 12 item):
  - **No response buffering.** The API already sends `X-Accel-Buffering: no` (nginx honours it). Caddy's `reverse_proxy` flushes `text/event-stream` at once by default.
  - **No compression on `/api/events`.** A gzip layer may hold back small events.
  - **Long-lived connections:** the proxy's read/idle timeout must be longer than the **25 s heartbeat** (nginx's `proxy_read_timeout` defaults to 60 s, which is fine).
  - **Don't add `ReadTimeout`/`WriteTimeout`/`IdleTimeout`** to `fiber.New` (`routes.go` says why).
  - **HTTP/2** (any HTTPS proxy) lifts the ~6-connections-per-host limit. Not needed now that hidden tabs close their stream, but it's what would make background-tab streams possible.
  - **One backend instance:** the hub is in memory. Two instances would need `LISTEN/NOTIFY` (see `decisions.md`).
  - **After deploying,** open a story in two browsers and check that a turn shows up in the other within a second. In devtools, `/api/events` should show `data:` lines arriving one by one.
- **Static adapter (SPA fallback):** with `adapter-static`, every route (`/stories/7`, `/library/5`, and especially the public `/read/<token>`, which people open cold from a chat message) must fall back to `index.html` (the `fallback` option).
- **Links use the client's origin:** invite and share links are built from `page.url.origin`.
- **Cookie:** it's `SameSite=Strict`, so the client and API must share a registrable domain.
  - The **PDF link** depends on this too: it's a plain top-level link to the API.
  - So does `EventSource` (`withCredentials: true`).
  - If the API ends up on the **same origin** (e.g. `/api` behind one proxy), check that SvelteKit's router doesn't intercept the PDF link (add `data-sveltekit-reload` or `rel="external"` if it does).
- **The PDF fonts are embedded** (`go:embed`), so the Docker image needs no font packages.
- **CI:**
  - `TestWrite`'s text check skips without `pdftotext`. Install `poppler-utils` in the CI image to run it.
  - Other candidates: `go vet`, `go test` with a Postgres service (`TEST_DATABASE_URL`), `npm run check`, `npm run lint`.
  - `TestEventStream` opens a local TCP port (`127.0.0.1:0`), which works on GitHub's runners.
- **Polling load:** about 2 small requests every 20 s per visible dashboard or story tab, plus one open stream per visible tab.
- **Phone width on this machine:** `resize_window` does nothing here. Inject a fixed 390 px same-origin `<iframe>` of the page instead.
- **Killing the backend from a script:** `pgrep -f`/`pkill -f` can kill the calling shell. Kill by port (the command above).
- **Restart after backend edits:** a running backend picks up neither code changes nor new migrations.

## Notes for Phase 13 (Web Push)

- Notifications for edits must contain no text, in the user's language.
- The places that publish live events (`notifyMembers` / `notifyUsers` in the handlers) are where most push notifications will be triggered too. The recipients differ, though: "your turn" goes to the next player only, and "turn completed" to the others.

## Unchanged from before

- **Tests:**
  - Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows (`dropMember` in `stories_test.go` deletes one membership row to make a gap, on its own test story).
  - **Handler test helpers:**
    - `newTestApp`, and `newLiveApp` (also returns the hub);
    - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`;
    - `wantText` (in `blind_test.go`);
    - in `edits_test.go`: `editPart`, `decide`, `getStory`, `decodeEdits`, `onlyRequest`, `requestOnTurn`;
    - in `pdf_test.go`: `get`, `wantPDF`, `wantDownloadError`, `endStory`;
    - in `events_test.go`: `listen` (subscribes players to the hub), then `want(what, event, players...)` / `none(what)`.
  - **DB test helpers:**
    - `write`, `skip`, `remove`, `join`, `positions`, `currentTurn`, `newBlindStory`, `visible`;
    - in `edits_test.go`: `load`, `part`, `request`, `edit`, `requestStatus`.
  - `db.CreateStory` needs `Visibility` set (the CHECK rejects `""`); the handler fills in the default.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant in `handler.go`, `docs/api.md`, `errors.ts`, en+tr). Phase 9 added neither.
- **Tailwind classes must appear in full in the source** (see `authorColours.ts`); building names like `text-${hue}-300` at runtime silently produces no CSS.
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
