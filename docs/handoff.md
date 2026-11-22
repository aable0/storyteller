# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 11: UI/UX: the pages (2026-11-22). It was done in one unattended session while the user slept; they asked for the phase to be finished and the app polished, with no questions.

**Next:** Phase 12: Deploy.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 11 built

Every page is rebuilt on the Phase 10 design system, and `docs/ui-audit.md` is fully worked through: every item is ticked, or struck out with a reason.

**The user's decisions, asked at the start:**
- the book PDF moves to **Newsreader** (Greek and Cyrillic are dropped);
- `GET /api/stories` is **extended** for richer dashboard and library rows;
- **all four old code-review findings are fixed**, including a new withdraw endpoint;
- the Phase 10 `/code-review` was **skipped**.

**Commits, in order:**
1. `634c1ba` **New `ui/` parts:**
   - `Sheet` (a bottom sheet on phones, a sticky panel from `lg`; one copy, hidden rather than removed);
   - `ToggleButton`, `RadioGroup` and `PageError`;
   - `TextField serif`, and `Button variant="danger-outline"`;
   - `CopyLink` rebuilt: it says "Copied", or asks to copy by hand.

   Tests and guide rows for each. ESLint's `no-undef` is off, since TypeScript checks names and it didn't know `generics="T"`.
2. `a04582e` **The story list:** `GET /api/stories` now has `members`, `partCount` and `lastActivityAt`. Finished stories also get `authors` and `opening`; active stories never carry text.
3. `6dbd3bf` **Dashboard and new-story form:**
   - **dashboard:** rows with members, part count and relative time (`lib/relativeTime.ts`), and a sage edge on your-turn rows;
   - **new-story form:** `novalidate` with `lib/storyForm.ts`, `RadioGroup`s, and the number fields always shown under their option (nothing moves).
4. `c5b7236` **Withdraw:** `POST /api/stories/:id/edit-requests/:requestId/withdraw` (requester only, pending only, the row is deleted) and an `edit_withdrawn` live event.
5. `f4fa0ee` **Story page:**
   - **top:** a turn line, the ¹² toggle, "Story info" and the requests notice;
   - **text and writing box:** `max-w-prose` text with the newest part underlined in sage, and a sticky writing box with the limit in its label;
   - **Story info** (`StoryInfo.svelte` in `Sheet`): the rules, edit requests as a word diff (`lib/wordDiff.ts`), the turn order, Edit my parts, the invite and host tools (`SkipTurn`, `EndStory`, Remove on `InlineConfirm`);
   - **removed:** the Refresh button; the stale notice has Try again instead.
6. `377e614` **Library, reader, public page and join page:**
   - library cards show the byline and the opening line;
   - the reader's controls are in a row above the book, and the share link sits behind "Share it";
   - `PageError` everywhere, and `Loading` while joining;
   - the drop cap rule is `hasDropCap`.
7. `c35b708` **The PDF in Newsreader:**
   - the static 16pt Regular and SemiBold;
   - `capHeight` 0.67, checked by a test;
   - the ornament is `*   *   *`;
   - no drop cap without a letter.
8. `913a176` **Clean-up:**
   - removed the legacy `.btn`/`.badge` and `FormElement.svelte`;
   - Tailwind's palette is now only on the reader's paper;
   - six unused messages removed.
9. `4218bee`, `d01096e` **Focus:** when the clicked control disappears (approve/reject, remove, end, save, cancel, withdraw, send, share), focus moves to something nearby instead of `<body>`.
10. `9bfbe2a` **Icon and phone settings:**
    - a favicon (an open book with a sage bookmark, `static/favicon.svg` plus a PNG);
    - `theme-color`;
    - `interactive-widget=resizes-content` in the viewport tag.
11. `6b0c111` **Clearer number errors:** "Enter a whole number from 10 to 2000." These are client-only codes `limit_chars_range` and `blind_window_range`.
12. `ffe3a83` **Writing box width:** edge to edge on phones only, and in line with the text from 640 px.
13. `ff7e4fa` and `7464204`: decisions.md, the UI guide's new rules, and the README ticks.

**The old review findings, all fixed:**
- the edit box keeping each part's text;
- no "Edit requests (0)";
- withdraw;
- the drop cap with punctuation only.

**Tests:**
- **client:** 74 Vitest tests (`npm test`), new this phase:
  - `Sheet`, `ToggleButton`, `RadioGroup` and `CopyLink`;
  - `storyForm`, `relativeTime`, `wordDiff` and `dropCap`;
  - `SkipTurn`, `WriteTurn` (through `WriteTurnHarness.test.svelte`), `EditParts` and `EditRequests`.
- **Go:**
  - the list fields and `shorten`;
  - withdraw (DB, handler, event);
  - the PDF's `capHeight`, Turkish glyphs and the no-drop-cap cases.

  All pass with `TEST_DATABASE_URL`.

**Checked in Chrome:**
- **Every page** at 390 px (iframe) and on desktop, in EN and TR: no sideways scroll, every input labelled. A JS sweep found no control under 44 px at 390 on the dashboard, the new-story form, story 11, the library and the reader.
- **Story page, host** (test story 13):
  - sending with Ctrl+Enter;
  - a live update with a half-typed turn, and another with a half-typed edit (both kept, focus kept);
  - approve and reject;
  - skip own turn with a draft, then `turn_moved` when it came back;
  - remove with block (rejoin refused);
  - end (focus on the title);
  - share;
  - the PDF (fetched; checked with `pdftotext`/`pdftoppm`).
- **Story page, member** (story 14):
  - joining through `/join/<token>`;
  - the one-word box with Enter;
  - requesting an edit, and withdrawing it from Edit my parts and from Story info.
- **Story page, phone sheet:** opening it, nested Escape (closes Remove first, then the sheet), focus back to "Story info", and Edit my parts from the sheet.
- **New-story form:** empty title and a number out of range (focus on the field), then a real blind story (story 15).
- **Keyboard on story 11:** the Tab order, the visible focus, and the requests notice, which focuses the panel's requests.

## Choices made while the user was away (please review)

These were judgement calls, recorded in `docs/decisions.md` where they matter. Change any you don't like:
- **The favicon:** an open book with a sage bookmark (`client/static/favicon.svg`).
- **The reader's ornament:** the header ornament changed from ⁂ to `***`, because Newsreader has no ⁂ and the PDF needed something it can draw. "❦ The End" stays (the ❦ comes from a fallback font).
- **Sharing:** the share link is behind a "Share it" button above the book, not shown open.
- **Edit my parts:** the writing box is hidden while it's on (the half-written turn is kept).
- **The Story info button** is a secondary button labelled "Story info", not the mockup's flat text.
- **Story page header:** the app header stays on the story page (the mockup had its own "‹ Dashboard" bar).
- **The edit-requests notice** is in the warning colour, so it isn't confused with the sage "your turn".
- **Removed and changed messages:** six unused translation keys are gone (e.g. "It's your turn!", "Refresh"), and the Edit button reads "Edit" / "Continue editing" (`story_edit_continue`). For screen readers the turn number is in brackets.

## Open items / manual steps

- **Run `/code-review`.** It hasn't been run for Phase 10 or Phase 11.
- **Not clicked through:**
  - **The real "Download PDF" click in Chrome:** the click saved no file to `~/Downloads`. Chrome may have shown a save dialog that screenshots can't see. The link itself answers 200 `application/pdf` with `Content-Disposition: attachment`. Please click it once.
  - **Logged-out views:** the public page and `/login` at 390 px in English (Chrome stays logged in as Alice).
  - **The empty dashboard and empty library** (no empty account was available). They use `EmptyState`.
  - **Remove with "Let them rejoin"** (block was clicked through; rejoin is the default and unchanged on the server).
  - **The pinned writing box with a real phone keyboard,** iOS especially. Check this on a real phone after deploying.
- **The backend was restarted by Claude** and runs in the background (log in the session's scratchpad). If `go run ./cmd/main.go` says "address already in use":
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data** in the dev DB (users `P3_Alice`, `P3_Bob`, `P3_Cem`, password `password123`):
  - **stories 1–12 as before:**
    - story 5 is finished and shared (token `4MwVcInqusBmjeL9V_qHSQ`);
    - story 11 is active, on Alice's turn 17, with Bob's two pending edit requests (left untouched on purpose);
  - **new this phase:**
    - story 13 "Phase 11 check" (finished and shared; Cem was removed and blocked);
    - story 14 "Phase 11 member view" (Bob hosts, one word, Bob's turn 3);
    - story 15 "Phase 11 form check" (blind, Alice's turn 1).

  The Phase 10 clean-up command still removes them all:
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, interface in English.
- **No new npm or Go packages.** The PDF fonts are now `backend/internal/pdf/fonts/Newsreader16pt-{Regular,SemiBold}.ttf` (from `productiontype/Newsreader`, OFL).

## Pitfalls found this phase

- **Svelte drops a space at the end of an element:** `<span class="sr-only">added: </span>` renders "added:". Write `{label + ' '}` (now in the UI guide).
- **`whitespace-pre-wrap` shows template indentation.** Put the text right against the tags (`>{text}</p`), as `StoryText` and `EditParts` do.
- **Mocking `$lib/api` in tests:** keep the real exports, because the session needs `onUnauthenticated`:
  ```ts
  vi.mock('$lib/api', async (original) => ({ ...(await original<object>()), api }));
  ```
- **A bound prop** (like `WriteTurn`'s `draft`) must be tested through a harness that binds it; `rerender` on the component alone loses local changes.
- **jsdom has no `matchMedia`.** `vitest-setup.ts` stubs it (no query matches, so tests run as a phone).
- **Testing in Chrome:**
  - `element.click()` from a script doesn't move focus, so call `.focus()` first when checking where focus returns;
  - a hot reload after an edit removes injected iframes;
  - the first load after starting the dev server can be blank while Vite compiles.
- **Restart the backend after Go changes:** the running one is the old binary (the PDF check showed ⁂ until a restart).
- **`npm run format` then `npm run lint`**, as before. The locale files are edited as text: the session used a small script that inserts and deletes keys without reformatting the plural entries.

## Notes for Phase 12 (Deploy)

Unchanged from Phase 10 (SSE through the proxy, the static adapter's SPA fallback, links from the client's origin, the `SameSite=Strict` cookie, the embedded PDF fonts, CI including `npm test`, the polling load, killing the backend by port, font weight, `npm audit`), plus:
- **The PDF link has `data-sveltekit-reload`,** so SvelteKit's router won't intercept it if the API ends up on the app's origin.
- **After deploying, check on a real phone (iOS and Android):**
  - the pinned writing box with the keyboard open;
  - the Story info sheet;
  - "Add to Home Screen" later, for Phase 13.
- **The favicon is static** (`favicon.svg`/`.png`). Phase 13's PWA icons can be drawn from the same SVG.
- **SSE details** (from Phase 9):
  - no response buffering (the API sends `X-Accel-Buffering: no`);
  - no compression on `/api/events`;
  - proxy timeouts longer than the 25 s heartbeat;
  - no `ReadTimeout`/`WriteTimeout`/`IdleTimeout` in `fiber.New`;
  - one backend instance.

  After deploying, check that a turn shows in another browser within a second.
- **`adapter-static` needs `fallback`,** especially for `/read/<token>` and `/join/<token>`, which people open cold from a chat message.
- **The cookie:** it's `SameSite=Strict`, so the client and API must share a registrable domain (the PDF link and `EventSource` depend on it).

## Notes for Phase 13 (Web Push)

- Notifications for edits must contain no text, in the user's language. There is a new event kind, `edit_withdrawn` (host and requester).
- `notifyMembers` / `notifyUsers` in the handlers are where most pushes will be triggered. "Your turn" goes to the next player only, and "turn completed" to the others.
- The PWA icons and manifest colours should come from `client/tokens.js` (canvas `#141312`, accent `#9DB58A`) and `client/static/favicon.svg`.

## Known limits (not fixed)

- **Live updates:**
  - a stream outlives its login until the tab hides or reloads;
  - there are extra refetches;
  - a hidden tab's title doesn't change;
  - single server only.
- **The PDF:**
  - the date is UTC;
  - it keeps only what Newsreader covers: Latin (Turkish included), no Greek, Cyrillic or emoji;
  - the title and drop cap use the text optical size, so they're slightly heavier than in the browser;
  - **drop caps can differ:** the PDF checks its rule after dropping characters the font lacks, while the reader checks the raw text. A story that starts with an emoji or a Greek word gets a drop cap in the PDF but not in the reader.
- **Withdrawn requests:** after a withdraw, the member's list shows that part's previous answered request again, if it had one (decisions.md).
- **Removing a member renumbers and recolours** the authors after them.
- **The skip guards the turn number, not the person.**
- **Re-sending the same pending edit text makes a new request ID.**
- **`/login` while logged in:** the address stays on `/login` until `/api/me` answers (the form never shows).

## Unchanged from before

- Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`). DB tests never delete rows.
- **Handler test helpers:**
  - `newTestApp`, `newLiveApp`;
  - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`, `wantText`;
  - the edit helpers in `edits_test.go` (`decide` also does `withdraw`);
  - `get`/`wantPDF`/`endStory` in `pdf_test.go`;
  - `listen`/`want`/`none` in `events_test.go`.
- **Never request an authenticated `/api/events`** through `send` or `app.Test`.
- **`db.CreateStory` needs `Visibility` set.**
- **Every new string** goes in both locale files.
- **Every new API error code** goes in four places: the constant in `handler.go`, `docs/api.md`, `errors.ts`, and en+tr. Client-only codes only go in `errors.ts` and the locale files:
  - `passwords_dont_match`, `turn_moved`, `field_required`;
  - `limit_chars_range`, `blind_window_range`.
- **Tailwind class names appear in full** in the source, one class per CSS property (`ui/styles.ts`).
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager is disabled.** If buttons seem dead right after signup, it's been re-enabled.
