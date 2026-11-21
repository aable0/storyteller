# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 10: UI/UX foundation (design system and app shell) (2026-11-22).

**Next:** Phase 11: UI/UX: the pages. Rebuild the dashboard, new-story form, story page, library, reader, public page and join page on the Phase 10 system, working through `docs/ui-audit.md`.

The user's raw notes are in `docs/idea-scratchpad.md`. That file is theirs and is in `.gitignore`, so leave it alone. Where it disagrees with the README, the README wins.

## What Phase 10 built

**Chosen with the user** (all in `docs/decisions.md`):
- **Direction "Night"**, picked from three story-page mockups, then revised from the user's own notes:
  - warm charcoal `#141312` and off-white `#E6E1D6`;
  - a **sage** accent `#9DB58A`, chosen over terracotta after comparing them on the same screen;
  - a separate red for destructive actions;
  - Newsreader for stories and titles, Inter for the interface;
  - flat controls (no pills, no boxes around lists);
  - **dark only**.
- **Story-page plan for Phase 11** (decisions.md, and the mockup below):
  - uniform prose;
  - the newest part with a thin sage underline;
  - a ¹² icon toggle for "who wrote what";
  - the writing box pinned to the bottom;
  - a "Story info" sheet for the turn order, edit requests, Edit my parts and the host tools;
  - a one-line "N edit requests are waiting →" notice;
  - the turn limit in the writing box's label.
- **Tests:** a contrast check in `npm run lint`, plus Vitest with Testing Library.
- **No "legacy wrapper":** it was planned in case the new theme was light. Since the app stays dark, the old pages are readable as they are.

**The mockup:**
- In the repo: `docs/mockups/story-page-night.html`. Open it in a browser; it needs internet for the Google Fonts.
- The user's private artifact: https://claude.ai/artifact/Bbtf6FCQ6LTqDZLtMRXoeU (version 2 is the chosen one).
- It shows three phone moments: reading on your turn, "who wrote what" on, and the Story info sheet with "End story" confirming.

**Commits:**
1. `39e6b0d` **Audit:** `docs/ui-audit.md`, with 74 problems per page (tagged visual/ux/a11y/tr, with measurements), the top 10, "Good, keep" and "Not covered". Phase 10 ticked 10 items and annotated 5 partly-fixed ones.
2. `bc79aea` **Direction**, recorded in decisions.md.
3. `5db3239` **Tokens and fonts:**
   - `client/tokens.js` holds the colours and the 8 author colours. `tailwind.config.ts` adds the colour classes, `text-meta/control/story/title`, `rounded-control/sheet` and `shadow-float`.
   - `scripts/check-contrast.js` checks 62 pairs in `npm run lint`. A mutation test proved it fails.
   - The `@fontsource-variable` Inter and Newsreader replace `font-sans`/`font-serif`, so the old pages got them too.
   - `app.css` base: `color-scheme: dark` and one `:focus-visible` sage outline.
   - `authorColours.ts` now uses `text-author-N` for the dark palette.
4. `a8140b0` **Components** in `client/src/components/ui/`:
   - Button, TextField, TextArea, Select (on `Field`), InlineConfirm, Notice, Badge, Panel, EmptyState and Loading, with shared class lists in `styles.ts`;
   - Vitest with Testing Library (`npm test`), in jsdom.
5. `8053a57` **App shell:**
   - a one-row header (45 px on phones, down from 146);
   - `AccountMenu.svelte`, holding "Signed in as", the language and Log out;
   - a skip link;
   - the stale `Notice`;
   - a new error page with a heading and its own 404 text.
6. `35b0e48` **Login and signup:**
   - the app name, a tagline and an invite note (when `redirectTo` is `/join/…`);
   - `novalidate` with their own checks (`lib/authForms.ts`: the server's rules and error codes, plus the client-only `field_required`), with errors under each field and focus on the first problem;
   - a wrong password clears the password field;
   - the form doesn't jump.
7. `ee4b363` **Rules:** `docs/ui-guide.md` (tokens, type, which component when, behaviour rules, the checklist before a page is done). CLAUDE.md points to it.
8. `31993b3`: this handoff, the mockup copy and the audit ticks.
9. `d9dd6e7` **Switcher fix**, found by clicking the rebuilt language switcher. A label-hidden select got a stray top margin (`Field` is now a flex column), and the share page's header gave it no width. Both switchers (the account menu and the share page) were used to switch to Turkish and back.
10. A decisions.md entry: the reader is in Newsreader now, and the PDF font is decided in Phase 11 (see the notes below).

**Tests:** `npm test` runs 27 tests:
- `InlineConfirm.test.ts`: focus in and out, Cancel before Yes, Escape, busy, errors. Removing the focus return made 2 of them fail.
- `Button`, `Notice` and `TextField` tests.
- `lib/authForms.test.ts`: the server's username, email and password rules, including Turkish passwords counted in characters and limited to 72 bytes.
- Backend tests are unchanged and pass.

**Checked in Chrome:**
- The header at 390 px in EN and TR, including with a two-digit count: no overflow.
- The account menu with the keyboard: Enter opens it, Tab moves inside it, Escape closes it and returns focus.
- The skip link.
- `/nope`.
- Login: empty, wrong password, invite note, and logging back in.
- Signup at 390 px in TR: all four client errors, and the server's "username taken" under its field (no account was created).
- The stale notice: shown with the backend stopped, gone on its own after a restart.
- The fonts' latin-ext files load for Turkish.
- The old story page and reader stay readable inside the new shell.
- The share page's header and `/nope`, in Turkish at 390 px.
- The event stream opens through the new shell (`/api/events` answers 200 after `/api/me` and `/api/stories`).

**Not clicked through:**
- **A live update arriving through the new shell.** The stream opens, but no event was triggered, since that would mean writing a test turn. The client code (`liveUpdates`, `autoRefresh`) is unchanged.
- **The language switcher on `/login`.** It's the same component as the two that were used, in the auth layout.
- **Login at 390 px in English** (it was checked in Turkish at 390 px, and in English on desktop).

## Open items / manual steps

- **`/code-review` hasn't been run for Phase 10.** Suggest it first, before starting Phase 11 work.
- **The backend was restarted by Claude** (for the stale-notice check) and runs in the background. If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **New npm packages:**
  - fonts: `@fontsource-variable/inter` and `/newsreader`;
  - dev only: `vitest`, `@testing-library/svelte`, `@testing-library/jest-dom` 6.10 (8.0 was 3 days old), `@testing-library/user-event` and `jsdom` 26.

  They're installed here; another checkout needs `npm install`.
- **Test data in the dev DB** is unchanged from Phase 9:
  - users `P3_Alice`, `P3_Bob` and `P3_Cem` (password `password123`), and stories 1–12;
  - story 5 is finished and shared (token `4MwVcInqusBmjeL9V_qHSQ`);
  - story 11 is active, on Alice's turn 17, with Bob's two pending edit requests.

  Cleanup:
  ```sh
  docker compose exec db psql -U storyteller -c "
    WITH t AS (SELECT id FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester'))
    DELETE FROM stories WHERE host_id IN (SELECT id FROM t)
       OR id IN (SELECT story_id FROM story_members WHERE user_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM contributions WHERE author_id IN (SELECT id FROM t))
       OR id IN (SELECT story_id FROM story_blocks WHERE user_id IN (SELECT id FROM t));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, interface in English (`localStorage.PARAGLIDE_LOCALE = 'en'`).
- **From Phase 8, still open:** an actual PDF download hasn't been clicked through in Chrome.

## Code review findings in older code (not fixed, waiting for the user)

The user chose to leave these; ask before fixing them. Phase 11 touches some of this code, which may be the moment.
- **The PDF drop cap can be only punctuation** (`internal/pdf/layout.go`, `splitDropCap`).
- **A pending edit request can't be withdrawn** (`db/edits.go`, `handlers/edits.go`).
- **"Edit requests (0)"** (`EditRequests.svelte`): shown after a failed approve/reject whose request is gone.
- **Switching the edit box to another part drops its text** (`EditParts.svelte`, `open()`).

## Notes for Phase 11 (the pages)

**Start from:**
- `docs/ui-guide.md`, the rules;
- `docs/ui-audit.md`, the problems, one checkbox each;
- the mockup above;
- the 2026-11-22 "Night" entry in `docs/decisions.md`.

The roadmap asks for every page at 390 px and on desktop, in both languages, with the keyboard.

**Use the components; don't copy classes.** If a page needs something new (a checkbox, a radio group, a sheet/dialog for "Story info", a toggle button), add it to `ui/`, with a test if it has behaviour, and a row in the guide.

**The story page** (the most important screen, mostly used on phones):
- **Writing box:** rebuild `TurnTextField` on `TextArea serif` with `counter` and `counterOver`. The many-sentences hint is `hint` with `hintTone="warning"`. Its error stays the `error` prop.
- **The single-word limit** uses an `<input>` today. Use `TextField`, or add a serif option to it.
- **Confirmations:** replace the three hand-built ones with `InlineConfirm`:
  - **SkipTurn** must keep its "only while it's still the same turn" guard. Use a function binding: `bind:open={() => confirmingTurn === turn, (v) => (confirmingTurn = v ? turn : null)}`.
  - **Members' remove** puts the rejoin/block radios in `children` and resets `block` in `onopen`.
  - **InlineConfirm doesn't close itself after `onconfirm`.** The page sets `open = false` (as SkipTurn and end-story do today on success and on some failures).
- **Must survive** (from Phase 9):
  - the `TurnDraft` living in the page;
  - `bind:busy` on every action component (it pauses `autoRefresh`);
  - `{#key story.id}` around the body;
  - the `stale` note from the load functions;
  - live updates.
- **"Story info" sheet:**
  - it needs focus management, like InlineConfirm: focus in on open, back to the button on close, Escape;
  - it becomes a side panel on wide screens.
  - Consider a native `<dialog>` with `showModal()` for the phone sheet, but test it with the `autoRefresh` pause.
- **Contrast check:** remove the two "until Phase 11" author backgrounds (`gray-950` and `blue-950`) from `scripts/check-contrast.js` once the old story page is gone, and add any new background the author colours appear on.
- **The newest-part marker** becomes the sage underline (decisions.md), replacing the `bg-blue-950` highlight in `StoryText`.

**The reader and the PDF** (decisions.md, "The reader is in Newsreader now…"):
- The reader now renders in Newsreader (through `font-serif`), but the book PDF still uses Noto Serif. The Phase 8 rule says the PDF matches the reader.
- Either embed Newsreader in the PDF (OFL; gopdf needs static TTFs, e.g. Regular and SemiBold from the Newsreader release, plus coverage checks for Greek/Cyrillic, which Newsreader lacks), or record in decisions.md why Noto Serif stays.

**Clean-up at the end of Phase 11:**
- delete the legacy `.btn`, `.btn-blue`, `.btn-secondary` and `.badge` in `app.css`, and `FormElement.svelte` (still used by `/stories/new`);
- `grep -rn 'gray-\|blue-\|text-white\|bg-black' client/src` should then find nothing but the reader's paper palette.

**Pitfalls found this phase:**
- **Two classes for the same CSS property** (e.g. `text-base` and `text-story`, `py-2` and `py-2.5`) are decided by Tailwind's CSS order, not the class order. `ui/styles.ts` builds each list so every property is set once.
- **`prettier-plugin-tailwindcss` re-sorts classes** once they exist as tokens. Run `npm run format` (or prettier on the files) before `npm run lint`.
- **Don't rewrite `messages/*.json` with `JSON.stringify`:** it reformats the plural entries (70 changed lines). Insert new keys as text before the final `}`.
- **Testing components:**
  - pass text snippets with `text()` from `ui/test-helpers.ts`;
  - change a bindable prop from outside with `rerender({ open: false })`;
  - focus changes after `tick()`, so use `waitFor`.
- **Muted text never goes on `bg-hover`** (4.4:1). The contrast script leaves that pair out on purpose.
- **Claude in Chrome** withholds a script's output when it contains anything that looks like an email address or cookie data. Return counts and ids, or take a screenshot.
- **Switching the language in tests:** set `localStorage.PARAGLIDE_LOCALE` and reload, then set it back to `'en'` at the end.
- **Phone width:** `resize_window` does nothing here. Inject a fixed 390 px same-origin `<iframe>`; a 2 px border on it eats into the width, so make it 394 px wide.

## Notes for Phase 12 (Deploy)

Unchanged from Phase 9 (SSE through the proxy, the static adapter's SPA fallback, links from the client's origin, the `SameSite=Strict` cookie, the embedded PDF fonts, CI, the polling load, killing the backend by port), plus:
- **CI also runs `npm test`** (the README's Phase 12 item now says so).
- **Font weight:** Inter and Newsreader's `opsz` files come to about 430 KB for latin plus latin-ext. They're cached after the first visit, and only the ranges a page uses are fetched. The `wght` (no optical size) files are smaller, if first-load size matters.
- **`npm audit`** lists advisories in dev tools (`@sveltejs/kit`, `esbuild`, `cookie`, and `@vitest/mocker` from the test runner). They only run on the dev machine, but updating dependencies before deploying is worth a look.
- **SSE details** (from Phase 9):
  - no response buffering (the API sends `X-Accel-Buffering: no`);
  - no compression on `/api/events`;
  - proxy timeouts longer than the 25 s heartbeat;
  - no `ReadTimeout`/`WriteTimeout`/`IdleTimeout` in `fiber.New`;
  - one backend instance, since the hub is in memory.

  After deploying, check that a turn shows in another browser within a second.
- **`adapter-static` needs `fallback`,** especially for `/read/<token>`, which people open cold from a chat message.
- **The cookie and the PDF link:** the cookie is `SameSite=Strict`, so the client and API must share a registrable domain. The PDF link and `EventSource` both depend on that. On the same origin, check that SvelteKit's router doesn't intercept the PDF link.

## Notes for Phase 13 (Web Push)

- Notifications for edits must contain no text, in the user's language.
- `notifyMembers` / `notifyUsers` in the handlers are where most pushes will be triggered. "Your turn" goes to the next player only, and "turn completed" to the others.
- The PWA icons and manifest colours should come from `client/tokens.js` (canvas `#141312`, accent `#9DB58A`).

## Known limits (not fixed)

- **Live updates:**
  - a stream outlives its login until the tab hides or reloads;
  - there are extra refetches;
  - a hidden tab's title doesn't change;
  - single server only.
- **The PDF date is UTC.**
- **The PDF drops anything outside Latin, Greek and Cyrillic.**
- **Removing a member renumbers and recolours** the authors after them.
- **The skip guards the turn number, not the person.**
- **Re-sending the same pending edit text makes a new request ID.**

## Unchanged from before

- Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`). DB tests never delete rows.
- **Handler test helpers:**
  - `newTestApp`, `newLiveApp`;
  - `newPlayer`, `createStory`, `writeTurn`, `decodeStory`, `wantText`;
  - the edit helpers in `edits_test.go`;
  - `get`/`wantPDF`/`endStory` in `pdf_test.go`;
  - `listen`/`want`/`none` in `events_test.go`.
- **Never request an authenticated `/api/events`** through `send` or `app.Test`.
- **`db.CreateStory` needs `Visibility` set.**
- **Every new string** goes in both locale files.
- **Every new API error code** goes in four places: the constant in `handler.go`, `docs/api.md`, `errors.ts`, and en+tr. Client-only codes (`passwords_dont_match`, `turn_moved`, `field_required`) only go in `errors.ts` and the locale files.
- **Tailwind class names appear in full** in the source.
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager is disabled.** If buttons seem dead right after signup, it's been re-enabled.
