# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 8: Author colours and book PDF (2026-11-22).

**Next:** Phase 9: Live updates (SSE).

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 8 built

**Chosen with the user** (recorded in `docs/decisions.md`):
- **Author colours:** the prose stays prose. Each part is in its author's colour and starts with a superscript **number**, explained by a legend. The old "who wrote what" list is gone.
- **The PDF has no words of its own:** names joined by commas, the date as `DD.MM.YYYY` (UTC), and `⁂` ornaments. There are no translations on the server.
- **The PDF has cream pages**, like the reader.
- **Characters the font lacks** (emoji) are left out of the PDF.

**Commits:**
1. **Colours** (`d39e3ce`):
   - `client/src/lib/authorColours.ts`: `authorNumbers(authors)` and `authorColour(n, variant)`. Two fixed palettes of 8 colours, written as full Tailwind class names; contrast ratios are in `decisions.md`.
   - `AuthorLegend.svelte`.
   - `StoryText.svelte` now **requires `authors`**, and the list branch is removed.
   - The reader drops its drop cap while colours are on.
   - With colours on, the story page shows "(edited)" as visible text.
2. **PDF** (`3412c6b`):
   - New package `backend/internal/pdf`:
     - `layout.go` is pure: `layout`, `wrap`, `splitDropCap`, `keepDrawable`;
     - `book.go` is gopdf: `Write`, `glyphChecker`, `drawable`;
     - Noto Serif Regular + Bold, embedded from `fonts/`, with `OFL.txt`.
   - `handlers/pdf.go`: `StoryPDF` (members, **finished only**, `story_not_finished` otherwise) and `SharedStoryPDF` (public).
   - Routes: `GET /api/stories/:id/pdf` and `GET /api/shared/:token/pdf`.
   - `pdfDisposition` builds `filename` (ASCII, Turkish letters lose their accents) and `filename*` (UTF-8).
   - `StoryReader` takes a `pdfUrl` and shows a "Download PDF" link: a plain `<a>`, no fetch.
   - New dependency: `github.com/signintech/gopdf` v0.38.6.
3. **Extra test** (`110c1eb`): Greek and Cyrillic read back from the PDF.
4. **Code review fixes** (`0965479`), all found by `/code-review` in the PDF code:
   - a glyph check failing partway now fails `Write` (it used to empty the text without an error); see `glyphs` in `book.go`;
   - header lines break to a new page like body lines, and the drop cap starts only where its 3 lines fit (`needLines`);
   - no ignored `fmt.Fprintf` results: the file-name helpers append to byte slices, and `keepDrawable` uses `strings.Map`.
5. **Stale turn drafts** (from the same review, Phase 5 code; chosen by the user):
   - the half-written turn now lives in the story page as a `TurnDraft` (`{ storyId, turn, text }`, `bind:draft` on `WriteTurn`), so it survives the box closing when your turn is skipped;
   - a draft whose turn moved on is refused once on the client with `turn_moved` (new client-only code in `errors.ts`, `error_turn_moved` in en and tr), then the next Send goes to the current turn.
   - Verified in Chrome on story 11 (both paths, plus a normal turn). That added turns 6–13 to story 11, with skips on 7 and 9; it's now Bob's turn 14.
   - **Phase 9 note:** when SSE refetches the story, this draft must survive too. It does, because it's page state, as long as updates go through `invalidateAll()`.

**Tests:**
- `internal/pdf/book_test.go`, no DB:
  - wrap, drop cap, `keepDrawable`, page numbers and margins, empty and one-letter stories;
  - `TestWrite` with real fonts. It reads the text back with `pdftotext` when that is installed and **skips that part otherwise**.
- `internal/handlers/pdf_test.go`:
  - members, removed members, strangers, logged out;
  - an active story, and an **active blind story** (no PDF and no hidden text in the answer);
  - shared with no login;
  - the `Content-Disposition` header for `Çay/Şöleni 🐉`.
  - It has its own `get` helper, because `send` drops response headers.
- `TestStoryRoutesNeedLogin` includes the PDF route.

**Verified in Chrome:**
- colours, legend and numbers on story 11 (dark) and on the public page (paper);
- Turkish at 390 px, on the story page and the library reader;
- the library's PDF link: its URL fetched with the login, plus a **real link click** to `/api/me` from `localhost:5173`, which showed that the `SameSite=Strict` cookie travels on a top-level navigation to `:3000`;
- the public page's PDF `href`;
- PDFs checked with `pdftotext` and `pdftoppm`.

**Not clicked through:** an actual PDF download in Chrome (it would save a file to Downloads). Click "Download PDF" on `/library/5` once to see the file in a real viewer.

## Open items / manual steps

- **The backend was restarted by Claude** and runs in the background with Phase 8 code. If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB** (unchanged in Phase 8):
  - users `P3_Alice`, `P3_Bob`, `P3_Cem` (password `password123`), and stories 1–12;
  - story 5 is finished and shared (token `4MwVcInqusBmjeL9V_qHSQ`), handy for the reader and PDF;
  - story 11 is active with edits, Bob's request on turn 4 is still pending, and it's Bob's turn 14.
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
- **Browser:** Chrome is logged in as `P3_Alice`, interface in English. To see a member's view, log in as `P3_Bob` with `fetch` to `/api/logout` and `/api/login` from the page, then switch back.

## Code review findings in older code (not fixed, waiting for the user)

The Phase 8 `/code-review` also found these, in Phase 5/7 code. The user chose to fix only the stale-draft bug (see commit 5 above) and leave these; ask before fixing them.
- **A pending edit request can't be withdrawn** (`db/edits.go`, `handlers/edits.go`). Typing the original text back gives `edit_unchanged`, and the old proposal stays pending. Possible fix: that case deletes the pending request (a design decision).
- **"Edit requests (0)"** (`EditRequests.svelte`): after a failed approve/reject whose request is gone after the refresh, the heading shows with an empty list.
- **Switching the edit box to another part drops its text** (`EditParts.svelte`, `open()`).

## Known limits (not fixed)

- **The PDF date is UTC.** For readers in Turkey (UTC+3), a story finished between 00:00 and 03:00 local time shows the previous day in the PDF, while the library page shows the local date. A fix would be a `?tz=` from the client or a fixed server time zone.
- **The PDF drops anything outside Latin, Greek and Cyrillic**: emoji, CJK, Arabic, Hebrew and so on. Adding fonts means switching fonts mid-line in `layout`/`Write`.
- **Removing a member renumbers and recolours** the authors listed after them, because numbers follow the byline order.
- **The skip guards the turn number, not the person** (from Phase 5/7). A stale "Skip Bob's turn?" in a second tab after a removal skips the next member.
- **Re-sending the same pending edit text makes a new request ID** (from Phase 7). It's harmless; the host's page refreshes on approve.

## Notes for Phase 9 (SSE)

- Events say only *what* changed, never text. The page refetches through `GET /api/stories/:id`, so `applyBlindWindow`, `hideRequestText` and `editRequestsFor` stay the only filters.
- **Actions that should emit events:**
  - `AddContribution`, `SkipTurn`, `JoinByInvite`, `RemoveMember`, `EndStory` (in `db/stories.go`);
  - `EditContribution` and `DecideEditRequest` (`db/edits.go`, handlers in `handlers/edits.go`);
  - a request dropped by `AddContribution` (blind) or by the end of the story.
- **Local state must survive a refetch.** `invalidateAll()` keeps the page's local state: the colours toggle, "Edit my parts", the open edit box, and the `WriteTurn` text. Keep using it (not a remount) when an event arrives.
- **The library and public reader** are finished stories; they don't need live updates.
- **Fiber v2 and SSE:** streaming uses `c.Context().SetBodyStreamWriter`. Check how a closed client is detected, and that `recover`/CORS still apply.
- The dashboard still doesn't show pending edit requests to the host.

## Notes for Phase 10 (Deploy)

- **Static adapter (SPA fallback):** with `adapter-static`, every route (`/stories/7`, `/library/5`, and especially the public `/read/<token>`, which people open cold from a chat message) must fall back to `index.html` (the `fallback` option).
- **Links use the client's origin:** invite and share links are built from `page.url.origin`.
- **Cookie:** it's `SameSite=Strict`, so the client and API must share a registrable domain. The **PDF link** depends on this too: it's a plain top-level link to the API, which works because the two origins are the same *site*. If the API ends up on the **same origin** (e.g. `/api` behind one proxy), check that SvelteKit's router doesn't intercept the link (add `data-sveltekit-reload` or `rel="external"` if it does).
- **The PDF fonts are embedded** (`go:embed`), so the Docker image needs no font packages. The binary is about 1.5 MB bigger.
- **CI:** `TestWrite`'s text check skips without `pdftotext`. Install `poppler-utils` in the CI image to run it. Other candidates: `go vet`, `go test` with a Postgres service (`TEST_DATABASE_URL`), `npm run check`, `npm run lint`.
- **Polling load:** about 2 small requests every 20 s per visible dashboard or story tab.
- **Phone width on this machine:** `resize_window` does nothing here. Inject a fixed 390 px same-origin `<iframe>` of the page instead.
- **Killing the backend from a script:** `pgrep -f`/`pkill -f` can kill the calling shell. Kill by port (the command above).
- **Restart after backend edits:** a running backend picks up neither code changes nor new migrations.

## Notes for Phase 11 (Web Push)

- Notifications for edits must contain no text, in the user's language.

## Unchanged from before

- **Tests:**
  - Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows (`dropMember` in `stories_test.go` deletes one membership row to make a gap, on its own test story).
  - **Handler test helpers:**
    - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`;
    - `wantText` (in `blind_test.go`);
    - in `edits_test.go`: `editPart`, `decide`, `getStory`, `decodeEdits`, `onlyRequest`, `requestOnTurn`;
    - in `pdf_test.go`: `get`, `wantPDF`, `wantDownloadError`, `endStory`.
  - **DB test helpers:**
    - `write`, `skip`, `remove`, `join`, `positions`, `currentTurn`, `newBlindStory`, `visible`;
    - in `edits_test.go`: `load`, `part`, `request`, `edit`, `requestStatus`.
  - `db.CreateStory` needs `Visibility` set (the CHECK rejects `""`); the handler fills in the default.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant in `handler.go`, `docs/api.md`, `errors.ts`, en+tr). Phase 8 added no error codes.
- **Tailwind classes must appear in full in the source** (see `authorColours.ts`); building names like `text-${hue}-300` at runtime silently produces no CSS.
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
