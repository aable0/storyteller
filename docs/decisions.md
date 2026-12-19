# Decisions

A short log of the non-obvious choices in this project and the reasons behind them. Add an entry whenever a decision is made that someone (including future you) might later ask "why is it like this?" about. Newest entries go at the bottom.

Format: **date: decision.** Why, plus the alternatives that were considered.

---

**2025-01-18: Svelte instead of React for the frontend.**
The project started with React and was switched to SvelteKit (commit `18ffe13`).

**2026-11-21: StoryTeller is an async, long-running story, not a live game.**
Friends write their turn whenever they get to it, possibly days apart. So there are no WebSockets, no presence, and no disconnect handling. Alternatives considered: live multiplayer rooms, an AI narrator, solo AI co-writing.

**2026-11-21: Private, friends-only scope.**
Public-scale concerns (moderation, rate limiting, stalled players, scaling) are postponed until the app is opened to strangers. They're listed under "Later / if we go public" in the README.

**2026-11-21: Keep the stack (Go Fiber + SvelteKit + PostgreSQL).**
Little code existed, so a rewrite would have been cheap, but the stack works and fits the project. Dependencies will be updated along the way.

**2026-11-21: Strict round-robin turns, no timers or skipping.**
In a small friend group an absent player isn't a real problem. Skip, kick and timer features are postponed. *Partly superseded on 2026-11-21:* the host will be able to skip and remove members (Phase 5). There are still no timers.

**2026-11-21: Accounts required to join a story.**
This reuses the existing auth. Guest joining (invite link plus a nickname) was considered and rejected for now.

**2026-11-21: The host sets each story's contribution limit (one word, one sentence, or N characters) and ends the story manually.**
There's no fixed story length. Only the character limit is strictly enforced. "One sentence" is a soft rule.

**2026-11-21: Members can join an active story by invite link and are added to the end of the turn order.**

**2026-11-21: Finished stories are kept in a library, with a public read-only share link.**

**2026-11-21: "Your turn" notifications are in-app only (dashboard badges).**
Email, push and chat-bot notifications are postponed. *Superseded on 2026-11-21:* browser Web Push is planned for Phase 11. Email and chat bots are still postponed.

**2026-11-21: The interface is bilingual (English and Turkish) through i18n, set up in Phase 2, before the main feature work.**
Adding i18n later would mean rewriting every page's strings.

**2026-11-21: Don't rewrite git history to remove the committed `.env`.**
The repo is private, so it's enough to untrack the file and change the secrets it contained.

**2026-11-21: Local PostgreSQL runs in Docker Compose, with dev-only credentials committed in `docker-compose.yml`.**
`psql` and a system Postgres aren't installed, and Docker makes the database reproducible (`docker compose down -v` resets it). The credentials (`storyteller`/`storyteller`) are only for this local container. The port is bound to `127.0.0.1`, so nothing outside the machine can reach it. Production (Phase 10, Deploy) will use real secrets that aren't in the repo. A second database, `storyteller_test`, is created by `docker/postgres/init.sql` so tests never touch development data. Postgres 19 is used because the project is new and has no data to migrate.

**2026-11-21: Migrations with goose, embedded in the binary and applied on backend startup.**
goose takes plain `.sql` files and can be used as a Go library, so migrations ship inside the binary (`embed`) and run automatically when the backend starts. There's no extra tool to install and no step to forget. The newer `goose.NewProvider` API is used instead of goose's package-level globals. Alternatives: golang-migrate (more ceremony: separate up/down files), or a manual migrate command (easy to forget). A Postgres advisory lock (`goose.WithSessionLocker`) makes concurrent runs wait for each other. That covers parallel test packages, and several instances starting at once if that ever happens.

**2026-11-21: Stay on Fiber v2 even though upstream now marks it deprecated in favour of v3.**
The "keep the stack" decision still holds. v2 still gets patch releases (updated to v2.52.16 in Phase 0), and v3 changes handler signatures and middleware, so moving would mean rewriting every handler now, while there are only two of them but also no need. Revisit before deploying (Phase 10) or if v2 stops getting security fixes.

**2026-11-21: The client reads `PUBLIC_API_URL` through `$env/static/public`.**
Static env vars are type-checked (`npm run check` fails if the variable is missing) and inlined at build time. The trade-off is that a built client is tied to one API URL. For the Phase 10 (Deploy) Docker builds the URL must be passed at **build** time, or this switches to `$env/dynamic/public` if one image needs to serve several environments.

**2026-11-21: The JWT carries only the user ID (`sub`), and the middleware loads the user from the database on every request.**
Phase 0 tokens held the username and email, which would go stale if either ever changed, and had no ID to look the user up by. With only `sub`, the database stays the single source of truth, and a deleted user is locked out at once. The cost is one primary-key query per authenticated request, which is nothing at friend-group scale. Tokens without a numeric `sub` (all Phase 0 tokens) are rejected, so everyone logs in once after the upgrade.

**2026-11-21: bcrypt cost lowered from 14 to 12.**
Cost 14 took about 2 s per hash on the dev machine, and every login and signup pays it. 12 is about 250 ms, which is still well above the commonly recommended minimum (10). Hashes made at cost 14 keep working, because bcrypt stores the cost inside the hash.

**2026-11-21: Logout is stateless: it only deletes the cookie.**
There's no server-side session or token blocklist, so a token copied before logout keeps working until it expires (30 days since Phase 3; it was 24 h before). For a private friend group that's an acceptable trade-off against keeping session state in the database. If it ever matters (e.g. "log out everywhere"), add a `token_version` column to `users`, put it in the token, and bump it on logout.

**2026-11-21: Usernames are ASCII (`A–Z a–z 0–9 _`, 3–20 characters), keep their case, and are unique ignoring case.**
Chosen with the user. ASCII names are easy to type on any keyboard and avoid Unicode case-folding traps (PostgreSQL turns both `İ` and `I` into `i`, but `ı` stays separate). Stories themselves can be in any language. Keeping the typed case lets people write "Ayse" rather than "ayse", while "ayse" can't register as a second account. Implemented with unique indexes on `lower(username)` and `lower(email)` (migration `00002`), not by lowercasing in Go, so the database is the single place the rule lives. Emails are also lowercased on input, since their case never matters. Alternative: forcing usernames to lowercase (simpler, but people can't choose capitalisation).

**2026-11-21: The client renders in the browser only (`ssr = false`) and keeps the session in a module-level `$state`.**
The login cookie belongs to the backend's origin and is httpOnly, so in production the SvelteKit server would never see it, and couldn't know who is logged in while rendering. Server rendering would also make module-level state dangerous: one copy of `session.svelte.ts` would be shared by every visitor's request. With SSR off, the session is a simple shared `$state` object filled from `GET /api/me`, and protected pages are guarded in a route-group `+layout.ts`. Trade-offs: the first page load shows nothing until the JavaScript runs, and there's no SEO, which doesn't matter for a private app. Bonus: the client can be built with `adapter-static` and served as plain files in Phase 10 (Deploy). Alternative: SSR with a `hooks.server.ts` that forwards the cookie to the API (more code, no real gain here).
**Hosting constraint for Phase 10 (Deploy):** the cookie is `SameSite=Strict`, so the browser only sends it when the client and the API are on the *same site*, meaning the same registrable domain. Different ports or subdomains are fine (`localhost:5173` → `localhost:3000`, or `app.example.com` → `api.example.com`). Two unrelated domains are not (e.g. `something.vercel.app` → `something.fly.dev`): login would succeed, but every later request would arrive without the cookie.

**2026-11-21: i18n with Paraglide JS v3, language picked in the browser, no locale in the URL.**
Paraglide compiles `client/messages/{en,tr}.json` into typed functions (`m.login_title()`), so a misspelled key or a missing parameter fails `npm run check`. It's SvelteKit's official i18n integration and actively maintained. `svelte-i18n` (string keys, no releases since 2024) and a hand-rolled dictionary (plurals and formatting would be ours to write) were considered.
- **Language detection:** strategies `localStorage` → `preferredLanguage` → `baseLocale`, i.e. the saved choice, else the browser language, else English. Nothing goes on the server and there's no DB column: the app is a client-only SPA, and a per-device choice is fine for a friend group.
- **No `/tr/...` URLs:** the `url` strategy would complicate `redirectTo`, `safeRedirect` and invite links for no benefit in a private app.
- **Switching reloads the page** (Paraglide's default). Message functions aren't reactive, and a reload re-renders everything in the new language with no extra wiring. The cost (a half-filled form is lost) is acceptable for a rare action.
- **Set up by hand rather than with `sv add paraglide`**, so only what a client-only app needs is added (no server hooks or URL routing). Settings live in `client/project.inlang/paraglide.config.js` so the Vite plugin and the `paraglide-js compile` CLI (run by `npm run check`, because `svelte-check` doesn't run Vite plugins) produce identical output.
- Paraglide falls back to English for a missing Turkish text instead of failing, so `npm run lint` also runs `scripts/check-messages.js`, which requires both files to have the same keys.

**2026-11-21: Logins last 30 days, with no renewal.**
Turns may be days apart, so the earlier 24-hour lifetime meant logging in on almost every visit. Chosen with the user over sliding renewal (re-issuing the cookie in `RequireAuth` when it's past half its life), which would keep active users logged in forever but needs more code and a test. The cost is that a stolen or pre-logout token stays valid for up to 30 days, which is acceptable for a private friend group (see the stateless-logout entry above). Existing 24-hour tokens keep working until they expire.

**2026-11-21: Whose turn it is is stored on the story (`turn_position`), so someone joining never takes a turn another member was already shown.**
Chosen with the user. Case: A, B and C have each written, so it's A's turn, and then D joins. With "turn = contribution count mod members", D's arrival would change whose turn it is to someone arbitrary. With "the member after the last writer", D (after C) would go next and A's "your turn" would vanish. Storing the current position, advancing it after each contribution and leaving it alone on join means A keeps the turn and D writes after C in the next round. It costs one column and one `UPDATE` per turn.

**2026-11-21: Story writes are serialized with a row lock (`SELECT … FOR UPDATE` on the story), and the client sends the turn number it's writing for.**
The lock makes "check whose turn it is, insert, advance the turn" atomic per story, without a stricter isolation level and its retry loop. The turn number sent by the client is what makes the `(story_id, turn_number)` uniqueness meaningful: without it, a host alone in a story (who always has the turn) could submit the same text twice from two tabs. A mismatch is the `turn_taken` error.

**2026-11-21: Deleting a user doesn't cascade into stories.**
Foreign keys to `users` keep the default `NO ACTION`, so deleting a user who hosts, joined or wrote in a story fails. The stories are the point of the app, and there's no account deletion feature yet, so failing loudly is safer than silently removing other people's story text. Deleting a story does cascade to its members and contributions.

**2026-11-21: Non-members get the same `404 story_not_found` as for a story that doesn't exist.**
Story IDs are sequential, so a distinct "403 not a member" would let anyone with an account find out which stories exist. One answer for both cases also means one error code to translate. A non-numeric ID gets the same answer, rather than its own `invalid_story_id` code. The trade-off: a friend who opens a story link before joining sees "doesn't exist, or you're not a member" rather than a more specific hint. The fix for that is the invite link.

**2026-11-21: Opening an invite link joins immediately; only the host sees the link, and only while the story is active.**
This follows the README ("anyone with an account who opens it joins"), with no extra confirm screen. The join is a `POST` sent from the page's `onMount`, not done by a `GET` or in a SvelteKit `load` (which may run early when a link is hovered), so merely fetching the URL changes nothing. Joining twice is harmless (`alreadyMember: true`). Only the host gets the token, because the README makes the host the one who invites. Once the story is finished, nobody gets it, because it can no longer be used. Phase 4's public read link must use a separate token.

**2026-11-21: Auto-refresh by polling in Phase 4; real-time updates come later.**
Decided with the user. Turns are usually hours apart, so the real need is "the page is current when I come back", not instant delivery. Phase 4 refetches on returning to the tab and polls about every 20 s while the tab is visible. That's client code only, with no backend change. Each poll reruns the page's loads, so it costs two small requests per open tab (the story and the layout's story list, which feeds the "waiting" count). Real-time updates (SSE, or WebSockets if two-way messaging is ever needed) are **planned** once the app has proven fun with friends. SSE fits better than WebSockets for this app: only the server pushes ("story X changed"), it works over plain HTTP with the existing cookie, and turns are still written with normal POSTs. When it comes, it can replace the polling timer without changing the rest of the page. *Update 2026-11-21:* SSE is now Phase 9, and polling stays as its fallback. *Update 2026-11-22:* built in Phase 9 (see "Live updates: one SSE stream per tab…" below); the 20 s polling is unchanged.

**2026-11-21: The library has its own reading page (`/library/[id]`), styled as a "paper" book page.**
Chosen with the user, over a dark page matching the rest of the app. The story page is a workspace (turn order, writing box, invite link); a finished story is something to reread and share, so it gets a calmer layout of its own. The text rendering is one shared component (`StoryText.svelte`), so the two pages can't drift apart. An active story's `/library/[id]` redirects to its story page.

**2026-11-21: Public share links: any member creates one on demand, it's a separate token, and it's permanent.**
Chosen with the user. The README says members can share a finished story, so any member (not only the host) gets the "Create a public link" button, and no link exists until someone wants one: finishing a story doesn't make it public by itself. The token lives in its own `share_token` column, never reusing `invite_token`, so a read link can't be used to join. A story has at most one link, so everyone shares the same one, and creating it is idempotent. There's no "stop sharing" (also the user's choice, to keep it simple); the UI says so before the link is created. If revoking is ever needed, it's setting the column back to NULL. The public endpoint sends an explicit, minimal shape (`publicStoryJSON`, no IDs or tokens), not the member's story object with fields blanked out, so a field added to `db.Story` later can't leak through it by accident.

**2026-11-21: A failed refresh keeps the last good data (in the load functions), and polling is started per page.**
Polling means a Wi-Fi blip or a server restart will eventually hit a refresh. Without care, `invalidateAll()` would replace the story with an error and unmount the writing box, losing a half-written turn. So the story page's `+page.ts` and the `(app)` layout's `+layout.ts` remember the last data that loaded, in a module variable keyed by user (and by story ID). After a `network_error` / `internal_error` they return that data with a `stale` flag, and the layout shows a "may be out of date" note. Real answers (`story_not_found`, `unauthenticated`) still replace the page. Doing it in the loads rather than the components keeps the pages simple, and covers the nav count and the library too. Module state is safe only because the app renders in the browser (`ssr = false`). Polling is switched on by the dashboard and the story page themselves (`autoRefresh(paused)`), not by the layout, because only they need it, and only the story page knows when to hold off (while a turn or "End story" is being sent).

**2026-11-21: More features before deploying (new Phases 5–9). Deploy becomes Phase 10, and Web Push is Phase 11.**
Decided with the user after Phase 4, from their feature notes. The phases are ordered by what each one builds on:
- **Phase 5, host skip/remove,** changes the turn engine. It records skips, and positions can now have gaps.
- **Phase 6, blind mode,** counts contributions "excluding skips".
- **Phase 7, edits,** must respect blind mode.
- **Phase 8, author colours and PDF,** builds on the existing show-authors toggle and the library's book layout.
- **Phase 9, SSE,** comes last of these because it needs every kind of event to exist.

The phases are kept small, because Phase 4 didn't fit into one session's context. Web Push goes **after** Deploy: phones only allow push over HTTPS, and iOS only for an app added to the home screen, so it can't be tested properly on localhost.

**2026-11-21: Live updates use SSE, not WebSockets.**
The earliest notes said "websocket", but the user's feature notes ask for one-way updates. Only the server pushes ("story X changed"), and turns are still sent as normal POSTs. SSE runs over plain HTTP, sends the existing cookie, and the browser reconnects it automatically. An event names *what* changed, and the page refetches through the normal API. So events never carry story text, and blind-mode filtering lives in one place.

**2026-11-21: Rules settled while planning Phases 5–11.**
Chosen with the user:
- A **removed member** loses access to the story, including in the library once it's finished. Their past text stays and keeps their name.
- The **host's immediate edits** apply only to their own contributions. Everyone else's edits go through a request the host approves.
- **Blind mode** is enforced by the server. While a blind story is active, its hidden text never leaves the API, including in edit requests, events and notifications.

**2026-11-21: A skipped turn is a row in `contributions` (`skipped = true`, no text).**
The README requires skips to be recorded so turn numbers stay in order, and blind mode (Phase 6) must be able to leave them out. Keeping them in `contributions` means one sequence of turn numbers, still protected by the unique `(story_id, turn_number)` rule, and "the next turn" stays `MAX(turn_number) + 1`. A separate `skips` table would split the sequence across two tables, which no single unique constraint can protect. The cost is that every reader of story text must filter `NOT skipped`. Today that's one place (`loadStory`), and `text` is NULL on skip rows (enforced by a CHECK), so a forgotten filter would fail loudly instead of showing an empty turn. The skip takes the turn number like a write does, so a double click can't skip two people.

**2026-11-21: Removing a member deletes their membership row; blocks live in their own table.**
The alternative was a soft delete (a `removed_at` column on `story_members`). Then every membership check, today's and every later phase's, would need `AND removed_at IS NULL`, and forgetting one would leak a story to someone who was removed. Deleting the row makes all the existing checks (`memberPosition`, `GetStoryForMember`, the dashboard join) fail for them with no changes. Their text is unaffected, because contributions reference `users`, not `story_members`. "Allow rejoining" then needs no record at all: they're simply a newcomer again, added at the end. Only "block" needs remembering, so it gets a small `story_blocks` table. Removing the turn holder passes the turn on without recording a skip: a skip means "this turn was passed over", and the removed member's turn simply no longer exists. The byline (`authors`) is the current members plus removed members who wrote something, so a removed writer is still credited, but someone removed without writing anything isn't.

**2026-11-21: Skip and remove work only on active stories; a blocked person is told why.**
Chosen with the user. Both are turn controls. Once a story is finished nothing changes in it, so every member keeps it in their library. A blocked person who opens the invite link sees "You can't join this story: the host removed you from it" (`join_blocked`), not a vague "no such link". In a friend group an honest message causes less confusion than a link that seems broken. There's no "unblock" yet; if it's ever needed, it's deleting the `story_blocks` row.

**2026-11-21: Blind mode is filtered in one place, `loadStory`, after the full story is loaded.**
Every API response that carries story text gets it from `loadStory` (through `GetStoryForMember` or `GetSharedStory`). So trimming there, as its last step, covers today's endpoints and any later one that reuses it, and no handler can forget. It trims the loaded rows in Go instead of adding `LIMIT N` to the SQL, for two reasons. The byline (`authors`) must still include a removed member whose text is all hidden. And the window has to count written turns only, while `NextTurn` counts skips too. Both come from the full list, and trimming last keeps them correct without extra queries. The cost is reading a few hidden rows that are thrown away, which is nothing at a friend group's story sizes. If a blind story ever had no window, it would hide everything rather than show everything (the CHECK makes that impossible anyway). The mode can't change after creation simply because no endpoint changes it.

Defaults approved with the Phase 6 plan:
- members get `hiddenCount`, so the page can say how many earlier parts are hidden (turn numbers already hint at it, and it reveals no text);
- `visibility` is optional in the API and defaults to `full`;
- the create form's default window is 3;
- "Show who wrote what" stays available on the visible parts;
- the public share page is unchanged. It only shows finished stories, where nothing is hidden, and it doesn't mention the mode.

**2026-11-21: Contribution edits: requests live in their own table, and a request whose part leaves the blind window is dropped.**
The README left open what happens to a pending request whose contribution drops out of view in a blind story before the host answers. Chosen with the user: it's **dropped** at once (in the same transaction as the turn that pushed the part out), and the requester sees "dropped" for that part, without any text. The alternative was to keep it and show the host a "hidden request" they could only reject, which is a dead end: the part can't come back into view while the story is active, and ending the story drops it anyway.

Defaults approved with the Phase 7 plan:
- **One pending request per part.** Sending another one **replaces** it: the old row is deleted and a new row (new ID) is inserted. Updating in place would let a host approve, from a page that's a few seconds old, text they never saw. With a new ID that approve gets "not found" and the page refreshes, the same idea as the turn number on a write.
- **The latest request per part** is what anyone sees: the host sees the pending ones, the requester sees theirs whatever the status. Older, answered requests stay in the table as history but aren't sent.
- **The text equal to the current text** is refused (`ErrEditUnchanged`): an "edit" that changes nothing would only make the host click.
- **Removing a member deletes their pending requests** rather than marking them dropped. The README only asks for them to go, and this way `dropped` always means the same thing ("that part is now hidden") if the member rejoins. Ending the story marks pending requests `dropped`; nobody sees them, because finished stories don't load requests.
- **Blind rule in one function.** `blindHiddenCount` is used both for what members see and for the locked checks in the edit functions, instead of a second "last N" SQL query that could disagree. Request text is cleared for any part that isn't visible (`hideRequestText`), as a second guard behind the drop.

**2026-11-21: Edits are made in an "Edit my parts" mode, and only the story page marks edited parts.**
Chosen with the user. A button switches the text into a list where your own visible parts have an Edit button, which opens a box in place with the same limit checks as the writing box (the shared `TurnTextField`). The alternative was to hang the Edit buttons on "Show who wrote what", which hides editing behind a reading option that Phase 8 turns into colour coding. The open box and its text live in `EditParts`, not in the list rows, so the 20 s auto-refresh keeps a half-typed edit, like the writing box. Edited parts get a small "(edited)" note (in the list, and in the hover title of the prose) on the **story page only**: the library and the public page show the finished text as a book, without marks. The host's pending requests are in the sidebar, with a "N edit requests are waiting ↓" link at the top of the story, since a phone shows the sidebar below the text.

**2026-11-22: "Show who wrote what" colours the prose, with a number per author as the second cue.**
Chosen with the user. The README asks for colour coding where colour isn't the only way to tell authors apart. Hover titles don't count, because most turns are read on phones. So each part keeps its place in the prose, is coloured by its author, and starts with a small superscript number. A legend above the text maps number, colour swatch and name. Numbers cost almost no space even in a one-word-per-turn story, where names before every part (the old list view, now gone) would drown the text. The alternatives were a coloured list (clear, but no longer reads as a story) and underline styles per author (only about five styles exist). Screen readers hear the author's name instead of the number. Details:
- **Number = place in `authors`** (the byline: members in turn order, then removed members who wrote something). It's keyed by username, since the public story has no user IDs. Removing a member renumbers (and recolours) the authors listed after them. That's acceptable for a friend group, and it keeps every surface (story page, library, public page) in agreement without storing anything.
- **Two fixed 8-colour palettes**, past 8 authors colours repeat but numbers stay unique. They're written out as full Tailwind class names in `authorColours.ts`, because Tailwind 3 drops classes built at runtime. Contrast (WCAG, AA needs 4.5:1): the `dark` shades (300: blue, rose, emerald, amber, violet, cyan, fuchsia, lime) are 10.6–15.4:1 on `gray-950` and 7.8–11.3:1 on the `blue-950` newest-part highlight; the `paper` shades (700 for blue, rose, violet, fuchsia; 800 for emerald, amber, cyan, lime, whose 700s were under 5.3:1) are 6.1–7.4:1 on `amber-50`.
- The reader's **drop cap is left out** while colours are on, since `::first-letter` would enlarge the first number.
- The story page's **"(edited)" mark** becomes visible text after the part while colours are on (it used to be in the list); otherwise it stays in the hover title.
- `EditParts` keeps its plain list: it already names each part's author, and the toggle is hidden while editing.

**2026-11-22: The book PDF is made on the server, with gopdf and an embedded Noto Serif.**
The README asks for a *direct* `.pdf` download that matches the library's book page and renders Turkish and other Unicode text with an embedded font. The options were:
- the browser's print dialog, which isn't a direct download and looks different in every browser;
- a client-side library (jsPDF, pdfmake), which would add a large bundle plus a base64 font to every page load of a phone-first app;
- generating it in Go. This was chosen: one plain link works from the library and the public page, the font ships once inside the server binary, and Go tests can check it.

[gopdf](https://github.com/signintech/gopdf) was picked because it's maintained, takes TTF fonts as bytes, writes only the glyphs used (a story PDF is about 30 KB, not 1.4 MB) and adds a ToUnicode map, so text can be copied and searched. `go-pdf/fpdf` was archived in 2025. The layout (word wrap, drop cap, page breaks) is in our own code, as a pure function the tests run with a fake measure.

Choices made with the user:
- **No words of its own.** The server has no translations, so instead of "Written by" / "The End" the PDF shows the names joined by commas, the date as `DD.MM.YYYY`, and ornaments. That avoids keeping a second set of translations in Go. The date is in **UTC**, because the server doesn't know the reader's time zone, so a story finished near midnight may show the neighbouring day.
- **Cream pages**, like the reader.
- **Characters the font lacks are left out** (mostly emoji). Embedding an emoji font would mean switching fonts mid-line and about 1 MB more. Noto Serif covers Latin (Turkish included), Greek and Cyrillic.

Other defaults:
- **A5**, a book's size.
- **Bold and regular only**: without words, nothing is italic.
- **`⁂` at both ends**: the reader's `❦` isn't in Noto Serif.
- **Only finished stories** have a PDF, so an active blind story's hidden text can't leak into one.
- The PDF is built in memory before sending, so a failure is still a JSON error and not half a file.
- A plain `<a href>` (rather than fetch-and-save) means an error shows as raw JSON in the browser. The link only appears on finished stories, so that's only reachable through an edited URL.

**2026-11-22: A half-written turn remembers which turn it was for.**
Found by `/code-review`. Since Phase 5 the host can skip a turn, so the turn number can change under a half-typed text: if your turn is skipped and comes back to you before the page refreshes, the box stays open and used to send the text as the new turn, past the `turn_taken` guard (the client sent the *current* number). If a refresh fell in between, the box closed and the text was lost. Now the page keeps the draft (`TurnDraft`, bound to `WriteTurn`) with the turn it was started for. A draft whose turn moved on isn't sent: the first Send explains (`turn_moved`, a client-only code) and keeps the text, and the next Send, made after seeing the new parts, goes to the current turn. The check is on the client because the server can't know when you started typing; sending the draft's original turn number to the server would only turn it into a `turn_taken` refusal, with a vaguer message.

**2026-11-22: Live updates: one SSE stream per tab, an in-memory hub, and events that only say "refetch".**
Phase 9. How the README's rules ("an event says only *what* changed", "polling stays as the fallback") were built:
- **One stream per tab, for the user, not per story.** The dashboard needs events from every story you're in, and the story page also shows the "waiting" count from the story list, so one `GET /api/events` per tab covers both. The server decides who gets an event; the client just refetches.
- **The event type has two fields, `storyId` and `kind`.** That makes "no text in events" true by construction, not by care. The kinds are there for debugging and for the Web Push notifications; today the client refetches on any of them.
- **Recipients:** most events go to every current member. A removed member also gets `member_removed`, so their open page finds out it lost access. Edit requests and rejections go only to the host and the requester, because nobody else's page changes and other members needn't know a request was made.
- **Published by the handlers, after the commit,** not from inside the `db` transaction: an event for a change that then rolled back would make tabs refetch for nothing, and the `db` package stays free of HTTP concerns. A failure to publish (loading the member list) is only logged.
- **In-memory hub, one server process.** Good enough for a friend group on one server. Running two backend instances would need the events shared between them (Postgres `LISTEN/NOTIFY` would do, without new infrastructure).
- **A full buffer drops the event** rather than blocking the request that published it. Each event only means "refetch", so 16 waiting ones already guarantee a refetch. The client refetches whenever its stream (re)connects, which covers events missed while disconnected.
- **`Serve` recovers its own panics**, because fasthttp runs the stream writer in its own goroutine where Fiber's `recover` middleware doesn't reach, and a panic there would stop the server.
- **The stream is closed while the tab is hidden** (chosen with the user). Keeping it open would let a background tab's title switch to "✍ Your turn", but over HTTP/1.1 a browser allows only about 6 connections per server, so 6 open StoryTeller tabs would stall every other request to the API. A hidden tab now behaves as it did with polling: nothing runs, and it refreshes when you come back. Web Push notifications will cover "your turn" in the background. If streams in hidden tabs are wanted later, the API must be served over HTTP/2 (which the HTTPS proxy from the Deploy phase normally does).
- **The client refetches on every event, and on every (re)connection,** without looking at `kind` or `storyId`. A turn in another story changes the header's "waiting" count, and a fresh connection may have missed events. A refetch is two small requests, so precision isn't worth extra code.
- **No server timeouts.** `fiber.New` has no `ReadTimeout`, `WriteTimeout` or `IdleTimeout`, and must not get one when deploying: it would cut every stream. The 25 s heartbeat keeps proxies from closing quiet streams, and notices tabs that are gone.

**2026-11-22: The story page starts fresh when you go to another story.**
Found by the Phase 9 `/code-review` (reported for the edit box; checking showed it was wider). SvelteKit reuses the page component between `/stories/A` and `/stories/B`, so local state carried over: an open "Yes, end it" or "Remove Bob?" panel from story A was still open on story B, one click away from ending or changing a story you never confirmed. It was reproduced in Chrome before the fix. Rather than tagging every component's state with a story ID, the page wraps its body in `{#key story.id}`, which recreates the child components for another story but not on a refresh (same ID), and an `$effect.pre` resets the page's own per-story state. The turn draft keeps its own story ID check, since it lives in the page.

**2026-11-22: A UI/UX overhaul before deploying (new Phases 10–11). Deploy becomes Phase 12, and Web Push is Phase 13.**
Decided with the user after Phase 9: the app works, but its look (default dark-gray Tailwind boxes) and some flows aren't good enough to hand to friends. Doing it before deploying means friends meet the final app, and the PWA icons and push notifications (Phase 13) can match the final look. Chosen with the user:
- **Visuals and UX:** layouts and flows are rethought where they're awkward, not only restyled.
- **Mockups first:** the direction (and light/dark) is picked from 2–3 contrasting mockups of the story page on a phone, not decided up front.
- **Two phases**, because a rewrite of every page doesn't fit one session's context: Phase 10 builds the design system (tokens, fonts, shared components), the app shell, and login/signup; Phase 11 rebuilds the remaining pages on it.

Older entries above say "Phase 10" for Deploy and "Phase 11" for Web Push; they mean Phases 12 and 13 now.

**2026-11-22: The redesign's direction is "Night": a dark, editorial reading app, dark only.**
Phase 10. Three contrasting story-page mockups were made at phone width: "Notebook" (light paper with ruled lines), "Night" (dark, with the writing box pinned to the bottom) and "Table" (bright game-night cards with player tokens). The user picked Night, then revised it with their own notes, because the first version looked like a generic dark dashboard:
- **Warm, not blue:** a warm charcoal page (`#141312`), off-white text (`#E6E1D6`) and a warm grey for secondary text.
- **Sage accent** (`#9DB58A`) for "your turn", focus and active states. Terracotta (`#C86D51`, the user's first idea) was compared with sage and iris on the same screens. Terracotta was dropped for two reasons: it sits too close to the red of destructive actions, and warm charcoal with terracotta and a serif is one of the most common "AI-generated" looks.
- **Destructive actions have their own red** (`#F08A80`), so "your turn" never looks like "can't be undone".
- **Newsreader** (a serif) for the story, the titles and the writing box, so drafting looks like the text you're continuing. **Inter** for the interface.
- **Flat controls,** with no pills or boxed lists. Structure comes from spacing and thin dividers.
- **Dark only.** One theme to design and keep at WCAG AA. The library reader and the book PDF keep their light paper page.

Story-page layout, for Phase 11:
- **Uniform prose** while "Show who wrote what" is off: no colours and no numbers.
- **The newest part gets a thin sage underline** (a shape, not only a colour).
- **The toggle is a small icon button at the top right.**
- **The writing box is pinned to the bottom of the screen,** with space under the story so it never covers text.
- **A "Story info" sheet** holds the turn order, edit requests, "Edit my parts" and the host's tools.
- **The host sees a one-line "N edit requests are waiting →" notice** under the header, instead of a badge.
- **The turn limit moves into the writing box's label** ("Write turn 7 · one sentence"), because "one word" and "one sentence" stories have no counter.

Two of the user's notes were adjusted for accessibility:
- **Input borders are a lighter warm grey** (`#77706A`) rather than the divider colour (`#2E2B29`, 1.3:1). WCAG asks for 3:1 for form-control edges.
- **13–14 px only for metadata.** Buttons, labels and inputs stay at 15–16 px or more: iPhone Safari zooms the page into any input under 16 px.

The old pages already sit on a dark background, so the "legacy wrapper" planned for a light theme isn't needed. They keep their old classes until Phase 11 rebuilds them.

**2026-11-22: The design tokens live in a plain `tokens.js`, and a lint script checks their contrast.**
Phase 10. The colours are written once in `client/tokens.js`, which two things read:
- `tailwind.config.ts`, which makes them classes;
- `scripts/check-contrast.js`, which `npm run lint` runs like the translations check.

It's a JS file rather than values inside the TypeScript Tailwind config so that a plain Node script can import it without a build step.

**Why the contrast check:** the README asks for text contrast at WCAG AA, and Phase 8's author colours were checked by hand once, with the numbers written into a comment that nothing kept true. The script lists the combinations the UI actually uses: text tokens on each surface, text on filled buttons, control edges and the focus ring (3:1), and the author colours on every background. A colour change that breaks one fails the lint. Some pairs are deliberately left out and documented: muted text on the `hover` background is 4.4:1, so hover backgrounds only carry full-colour text.

**Dark only means plain values,** not CSS variables. There's no theme to switch, and fixed values keep the classes simple.

**Tailwind's own palette stays** while the old pages exist. Phase 11 can remove the legacy classes once nothing uses them. *(Done in Phase 11: only the reader's paper page still uses Tailwind's palette.)*

**Fonts are self-hosted** from `@fontsource-variable/*`, imported through Vite, rather than loaded from Google Fonts. The reasons: no third-party request on every page, it works offline in development, and the files are versioned with the app. The packages split each font by character range (`unicode-range`), so the latin-ext file with ğ, ş, İ and ı is only fetched when a page shows those letters. In Chrome, both fonts loaded their latin and latin-ext files on a Turkish page. Replacing Tailwind's `font-sans` and `font-serif` means the old pages got the new fonts too, fixing the audit's "monospace-looking UI" at once.

**The author colours were re-picked for the warm charcoal** (`#141312`), and are kept away from the sage accent and the danger red:
- blue `#8FB8F2`, mint `#8FD1A8`, violet `#C3A8F0`, gold `#E3C46F`, pink `#EBA3C7`, cyan `#7FCFD8`, peach `#F2B48C`, lime `#C2D67A`;
- on `canvas` they are 9.0–11.7:1, and on `raised` 8.3–10.8:1;
- until Phase 11 rebuilds the story page, they are also checked on its old text card (`gray-950`) and newest-part highlight (`blue-950`).

The paper palette (the reader) is unchanged.

**2026-11-22: Client tests use Vitest and Testing Library, starting with the ui/ components.**
Phase 10. The client had no test runner. Until now, client logic was checked through the Go tests (the API) and by hand in Chrome. The shared components carry behaviour that every later page relies on, so they get tests:
- the two-step confirmation's order and focus handling;
- buttons vs links;
- which notices are announced;
- how fields wire their errors to screen readers.

Chosen with the user:
- **Vitest**, because it runs on the Vite config SvelteKit already has, so `$lib` and Paraglide work in tests without extra setup.
- **@testing-library/svelte**, because its queries go through roles and labels, like a screen reader does. A test that finds "the button named Cancel" also checks that it *is* a button named Cancel.

It runs in **jsdom**, a simulated browser, which is enough for behaviour; layout is still checked in Chrome. `npm test` compiles the translations first, like `npm run check`.

**2026-11-22: The reader is in Newsreader now, and the book PDF's font is decided in Phase 11.**
Phase 10 replaced Tailwind's `font-serif` with Newsreader, so the library reader and the public page changed font. Before, they used the system serif (e.g. Georgia), which already wasn't the PDF's Noto Serif. The Phase 8 rule says the PDF matches the reader, so this has to be settled. It's left to Phase 11, which rebuilds the reader anyway. The two options:
- **Embed Newsreader in the PDF.** It's OFL. gopdf needs static TTFs, so the Regular and SemiBold files would come from the Newsreader release. Newsreader has no Greek or Cyrillic, which Noto Serif covers today, so the PDF would drop those letters, or need a fallback font.
- **Keep Noto Serif** and say here why.

*Decided in Phase 11:* **the PDF is in Newsreader too.** The user chose it on 2026-11-22, so the PDF matches the reader again (the Phase 8 rule).
- **Files:** the static "16pt" (text) cut, Regular and SemiBold, from the official repository (`productiontype/Newsreader`, `fonts/static/ttf/`, about 125 KB each), replacing Noto Serif (about 1.4 MB for the two).
- **Optical size:** the body is 11.5 pt, closest to the 16pt cut. The title and drop cap use the same cut, so they're a little heavier than the browser's (which picks a display optical size). That wasn't worth a third file.
- **What changed with it:**
  - `capHeight` is 0.67 (1340/2000 units), and a test reads it from the file;
  - Newsreader has no ⁂ or ❦, so the ornament is `*   *   *`, and the reader's header ornament changed to match;
  - **Greek and Cyrillic are now left out of the PDF.** This friend group writes in Turkish and English, and a Noto fallback would have meant mixing fonts inside a line.
- **The drop cap rule** (a code-review finding) is shared: no drop cap unless the text starts with a letter or digit after any punctuation, in both the reader (`hasDropCap`) and the PDF (`splitDropCap`).

**2026-11-22: A withdrawn edit request is deleted, not given a "withdrawn" status.**
Phase 11 (a code-review finding from Phase 7: a member couldn't take back a pending request). A pending request that is replaced by a newer one is already deleted, because it was never answered and so has no history worth keeping. Withdrawing is the same situation, so it does the same, and needs no migration or new status for the client to translate. The side effect: if the member had an earlier, answered request on that part, their list shows that answer again ("The host rejected your edit"). That is still true, so it was accepted. The host and the requester get an `edit_withdrawn` live event.

**2026-11-22: How the story page was built (Phase 11).**
The layout was chosen in Phase 10 (the "Night" entry). These are the choices made while building it:
- **"Story info" is one block of content, not a native `<dialog>`.** On phones it's a modal bottom sheet, and from `lg` the same element is a side panel that is always shown (`ui/Sheet`). A `<dialog>` with `showModal()` can't also be a static panel, so it would have meant two copies of the content: duplicate ids, and two of every confirmation with its own state. The custom sheet does what the dialog would have done: it moves focus in, keeps Tab inside, closes on Escape, returns focus to the opener, and stops the page scrolling. Closing only hides it (CSS), so a request that is still being sent from inside it keeps its `busy` flag, and auto-refresh stays paused until it's done. An Escape that an open `InlineConfirm` inside already handled only closes the confirmation.
- **The writing box is `sticky`, not `fixed`.** It sits at the end of the content column and sticks to the bottom of the screen while the story scrolls above it. When you reach the end, it's simply in its place after the last line. So it never covers text, and its height (an error line, the hint) needs no padding to make room for it. On Android the viewport tag's `interactive-widget=resizes-content` keeps it above the keyboard.
- **The writing box is hidden while "Edit my parts" is on.** On a phone, two text boxes plus the list didn't fit. The half-written turn is kept in the page (`TurnDraft`), so it comes back unchanged.
- **The Refresh button is gone.** The page updates live, every 20 s, and when you return to the tab. When the server can't be reached, the "may be out of date" notice now has its own Try again.
- **Edit requests show a word diff** (`lib/wordDiff.ts`, a longest-common-subsequence over words and punctuation), so a small change like an added ", please" is easy to spot. Removed words are struck through and added words are underlined in sage, with "removed:"/"added:" for screen readers.
- **When a story ends while you're looking at it**, the sheet closes and focus goes to the title, because the tools that were in the sheet are gone.

**2026-11-22: Host on a single small server with Docker Compose.**
The server already runs the user's other services behind Caddy, with off-site backups. One small machine is plenty for a friend group, and the live-update hub keeps its state in memory, so the app must run as a single instance anyway. Alternatives considered: Fly.io and Railway, which would mean another account and more moving parts for no gain at this size.

**2026-11-22: Images are built on the server, driven from the dev PC (`DOCKER_HOST=ssh://…`).**
The dev PC's upload is very slow. Building on the server uploads only the source (about 1–2 MB), and the server downloads the base images and npm packages itself. Alternatives considered:
- **Building locally and shipping the images** (`docker save | ssh docker load`): about 40–50 MB per deploy, a few minutes each time.
- **A git clone on the server:** this would need a GitHub key on the server.
- **A registry fed by CI:** more setup than a solo project needs.

The cost is that the Node and Go builds use the server's RAM, so `deploy.sh` runs them one at a time.

**2026-11-22: A Caddy container serves the client and proxies `/api`, instead of the Go server serving the files.**
The Go API stays a pure JSON API with no code changes. The host's Caddy needs just one `reverse_proxy` line. The SPA fallback and cache headers are a few lines of Caddyfile, and the user already knows Caddy. The cost is a second proxy hop. Caddy passes Server-Sent Events through without buffering, and nothing compresses `/api`, so live updates aren't affected.

**2026-11-22: `adapter-static` with `fallback: 'index.html'`.**
Every page already renders in the browser (`ssr = false`), so a Node server would add nothing. Paths without a file of their own (`/join/<token>`, `/read/<token>`, `/stories/12`) get `index.html`, and the client router shows the right page. The exception is `/_app/*`, where a missing file is a real 404: a tab still open on an old build after a deploy then fails to load a chunk cleanly, instead of getting HTML for a script.
- **Version:** `adapter-static` 4 needs SvelteKit 3, so the project uses version 3, the SvelteKit 2 line.
- **Dependencies:** `npm audit fix` (non-breaking only) moved Svelte from 5.19 to 5.59 and Kit from 2.16 to 2.70. The remaining advisories are in dev tools (Vite, esbuild, Vitest) or in Kit's server and form features, which a static build doesn't use; fixing them needs major upgrades.
- **Lint:** the old `eslint-plugin-svelte` 2 compiles every component as a custom element, so Svelte 5.5x warns about `...rest` props. `eslint.config.js` drops only that warning.

**2026-11-22: The API image is a static Go binary on `distroless/static:nonroot`.**
It has no shell and no package manager, and runs as a non-root user with a read-only filesystem. The migrations and PDF fonts are already embedded with `go:embed`, so the binary is the whole app (the image is about 27 MB).

**2026-11-22: Signup needs a shared code (`REGISTRATION_CODE`).**
The site is on the public internet, and before this anyone who found it could make an account. The friends share one code, typed in an extra signup field.
- **Compose:** the production file refuses to start without a code. In development it's optional, and empty means open signup.
- **The check:** the server compares the trimmed code in constant time, after the field checks and before bcrypt, and answers `403 registration_code_invalid`.
- **Alternatives considered:**
  - **Leaving signup open:** stories are members-only anyway, but anyone could create accounts.
  - **A switch to turn signup off:** new friends would need the owner to flip it back on.
  - **Letting an invite link stand in for the code:** neater, but more code. Reconsider it if typing the code annoys people.
- **No rate limiting** (scope rule), so the code should be long enough not to guess: a few words beats four characters.

**2026-11-22: Backups are nightly `pg_dump`s, copied off the server by its existing backup job.**
`backup.sh` dumps the database every night at 03:30 into `~/story-teller/backups` and keeps 30 days. The server's existing off-site backup job (now daily) copies the home folder, these dumps included, to another place.
- **What's backed up:** dumps, not the volume's files, which aren't safe to copy while Postgres runs.
- **How it runs:** plain cron, not a backup container, so it's easy to see and run by hand.
- **The worst case:** the server disk dying loses at most a day.
- **The restore drill** (`restore-check.sh`) restores into a scratch database and compares row counts, so "we have backups" is something checked, not assumed.
- **Alternatives considered:**
  - **A `pg_dump` sidecar container:** less visible.
  - **WAL archiving / point-in-time recovery:** far more than a friend group needs.

**2026-11-22: CI runs the pre-commit checks, the DB tests and both image builds.**
GitHub Actions runs three jobs on every push and pull request:
- **backend:** `gofmt`, `go vet`, `go build`, and `go test` against a Postgres service container, so the DB tests run instead of being skipped;
- **client:** `npm run check`, `lint`, `test` and `build`;
- **docker:** the two production images.

`PUBLIC_API_URL` is set to an empty string in the client job, because `client/.env` isn't in git and `$env/static/public` fails on a missing variable. CI doesn't deploy: the server isn't reachable from GitHub, and deploying stays a deliberate `./deploy/deploy.sh`.

**2026-11-22: Deploys need `docker buildx` (BuildKit), with cache mounts for Go and npm.**
Without buildx, the Docker CLI fell back to the old builder. Its cache lives in intermediate images, which `docker image prune` in `deploy.sh` removed, so every deploy re-downloaded all modules and packages and recompiled everything on the server: 6.5 minutes.
- **BuildKit** keeps its cache apart from images.
- **The `--mount=type=cache` lines** keep Go's module and build caches and npm's download cache between builds.
- **The result:** an unchanged deploy takes about 20 s, and a code change in both Go and Svelte about 1 min.
- **The guard:** `deploy.sh` stops with an install hint when buildx is missing.


**2026-11-22: The service worker caches nothing; it exists for installing the app and for push.**
A PWA's service worker usually caches the app for offline use. StoryTeller is useless offline (every page needs the API), and a caching worker is the classic way to leave an old version stuck on a phone after a deploy.
- **What it does:** no `fetch` handler, so every request goes to the network as before. It only takes over at once and handles notification clicks (and, from Phase 13's settings work, `push`).
- **Clicking a notification** never reloads an open window: the worker asks the page to navigate inside the app (`postMessage` → `goto`), because half-typed turns and edits live only in the page's memory. A window already on the right page is just focused.
- **Alternative considered:** offline caching of the app shell. It would only make the app open faster when the server is unreachable, where it still couldn't do anything.

**2026-11-22: Push notifications are per browser, and the browser tells the server its language.**
Chosen with the user: the Settings switch means "notifications on **this device**". A Web Push subscription belongs to one browser anyway, so a phone can be on and a laptop off.
- **One row per browser** (`push_subscriptions`, unique `endpoint`):
  - turning the switch off, or logging out there, deletes it;
  - if another user logs in on the same browser and turns it on, the row moves to them, so a browser never notifies two accounts.
- **The language is stored with the subscription.** The app keeps its language in `localStorage`, which a service worker can't read, and the server never knew it. The page sends `locale` with the subscription and re-sends it on every load, so switching the language (which reloads the page) updates it.
- **The server words nothing.** It sends the service worker only the kind, the story's ID and title, a name and the locale, and the worker builds the text from the normal Paraglide messages. So every user-facing string stays in `messages/*.json`, and none of it has to be duplicated in Go.
- **Only the browsers' push services are accepted as endpoints** (Google, Mozilla, Microsoft, Apple; `pushServices` in `handlers/push.go`). *Changed after the code review:* the first version took any `https://` URL, reasoning that only friends can register one. But the server POSTs to that URL, and "Send a test notification" reports whether it answered. So any account could make the API call addresses on the server's private network and learn which ones respond. A browser on a push service not in the list can't turn notifications on; add its host if one turns up.
- **The endpoints are POSTs** (`/api/push/subscribe`, `/unsubscribe`), like every other action in the API, so CORS and the client's `api()` needed no change.
- **The device remembers who turned it on** (`localStorage`). If someone else logs in there later without the first user having logged out (the login simply expired), the page cancels that subscription instead of re-sending it under the new user. The new user then turns it on for themselves if they want.

**2026-11-22: Who gets which notification, and what it says.**
The README's list, filled in with the user:
- **Turns.** The new turn holder gets "your turn" and nothing else. The other members get "<writer> wrote a turn".
- **Skips and removals.** Chosen with the user: a skip, or removing the member whose turn it was, sends "your turn" to the new holder and "the turn passed to <name>" to the others, the skipped player included. The removed member gets nothing; removing anyone else moves no turn and sends nothing.
- **What's left out:**
  - joins, withdrawn requests and requests dropped by blind mode (not in the roadmap);
  - the host's own edits (nobody needs to act).

  The actor never hears about their own action.
- **The story's title is shown** (chosen with the user). It tells you which story at a glance, members know it anyway, and blind mode hides parts, not titles. A username is the only other content.
- **Sending is in the background** (a goroutine per action, with its own timeout), so writing a turn doesn't wait for Google's or Apple's servers. A notification lost to a crash is acceptable: the dashboard still shows whose turn it is.
- **Turn news and edit news replace each other only within their own kind** (`Topic`/tag `turn-<id>` and `edit-<id>`), so an "edit rejected" can't wipe out a waiting "your turn".
- **The decisions live in the handlers** (`pushes.go`), next to the live-update calls, where the story's state after the change is known. The `push` package only sends.

**2026-11-22: The API shuts down gracefully, so a deploy doesn't drop notifications.**
Found in the code review: pushes are sent in the background, and a deploy restarts the API, which used to kill sends still on their way to Google or Apple. A turn written a moment before a deploy could then leave the next player un-notified. Now SIGTERM (`docker stop`):
1. stops new requests (`app.ShutdownWithTimeout`, 5 s: live-update streams never end by themselves, and the tabs reconnect);
2. waits for the pending sends (`pusher.Wait()`, at most their 30 s timeout).

`deploy/compose.yaml` gives the API `stop_grace_period: 40s`, because Docker's default 10 s would cut the wait short. A deploy normally takes no longer: the wait only lasts while sends are in flight.

**2026-12-19: The repo is public (MIT), with its history rewritten first.**
This replaces the 2026-11-21 decision not to rewrite history, which held only while the repo was private. Before publishing, `git filter-repo` removed `backend/.env` (an old local database password and JWT key, both long replaced) from every commit, and replaced the production server's details in the files and commit messages: SSH host, network addresses, backup setup, and the server's name in the docs. The commit emails were kept. The old private repo was renamed to `storyteller-archive`, and the clean history went to a new repo, because GitHub keeps old commits reachable after a force-push.
- **No setup details in the repo:** `deploy.sh` reads its SSH target from the git-ignored `deploy/deploy.env`; the domain and the web port come from the server's `.env` (`DOMAIN`, `WEB_PORT`); `docs/deploy.md` is a generic self-hosting guide. Notes about this deployment's own server live in the git-ignored `docs/private/runbook.md`.
- **MIT:** the simplest licence that lets anyone reuse the code. The bundled fonts keep their own licence (SIL OFL).
- **The roadmap moved** to `docs/roadmap.md`, so the README can describe the project to visitors.
