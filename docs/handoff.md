# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** Phase 4: Dashboard and library (2026-11-21).

**Next:** Phase 5: Host turn controls (skip and remove).

**Roadmap re-planned after Phase 4** (README, and `docs/decisions.md` dated 2026-11-21): new Phases 5–9 come before deploying. They are host controls, blind mode, edits, author colours with a PDF, and SSE. Deploy is now **Phase 10**, and Web Push is **Phase 11**. The user's raw notes are in `docs/idea-scratchpad.md`. That file is untracked and theirs, so leave it alone. Where it disagrees with the README (edit rules, "websocket"), the README wins.

## What Phase 4 built

**Decisions made with the user** (details in `docs/decisions.md`):
- **Public share links:** any member creates one on demand. One link per story, and it's **permanent** (no "stop sharing").
- **Reading view:** a "paper page": a cream card, serif text, a drop cap, and "The End".

**Backend**
- **`GET /api/stories`** now returns `turnHolder` (`{id, username}`, or `null` once finished) and `finishedAt` for each story (`ListStoriesForUser` LEFT JOINs the member at `turn_position`).
- **Migration `00004_add_share_token.sql`:**
  - `stories.share_token` (unique, NULL until shared);
  - a CHECK that only finished stories can have one.
- **`db.ShareStory`** (idempotent, under the row lock) and **`db.GetSharedStory`**. Both story loaders share one helper, `loadStory`.
- **New endpoints:**
  - `POST /api/stories/:id/share` 🔒 → `{shareToken}`;
  - `GET /api/shared/:token`: **public**, outside `RequireAuth`. It returns an explicit minimal `publicStoryJSON` with no IDs, tokens or emails.
- **Members' story object:** gets `shareToken` once the story is shared.
- **New error codes:** `story_not_finished` (409) and `share_not_found` (404), in all four places.
- **Rename:** `newInviteToken` → `newToken`, now used for both kinds of token.

**Client**
- **Story list in the `(app)` layout load:**
  - The header, dashboard and library all use it.
  - The load reads `url.pathname` on purpose, so SvelteKit reruns it on every navigation and the count is right straight after creating or joining a story.
- **Nav:** a blue count pill on "Dashboard". Screen readers get a **plural** message (Paraglide variants; see "Translations" in `architecture.md`). `scripts/check-messages.js` now checks variant texts too.
- **Dashboard:**
  - shows active stories only, yours first, with a "Your turn" badge or "Waiting for …";
  - links to the library;
  - has two empty states.
- **Library** (`/library`) and **reader** (`/library/[id]`, a `StoryReader.svelte` paper page) with a "Share it" section. An active story's `/library/[id]` redirects to `/stories/[id]`.
- **Public page** `/read/[token]`: a top-level route with no login.
- **New components:** `StoryText.svelte` (prose / "who wrote what", shared by the story page and the reader) and `CopyLink.svelte` (invite and share links).
- **Auto-refresh** (`src/lib/autoRefresh.svelte.ts`):
  - The dashboard and story page refetch every 20 s while the tab is visible, and at once on returning to it.
  - Nothing is fetched in a hidden tab, and nothing while a turn or "End story" is being sent (`WriteTurn`'s bindable `busy`).
- **Keep-last-good:** after a `network_error`/`internal_error`, the layout and story loads return the last data they got, marked stale, and the layout shows a yellow note. So a Wi-Fi blip never wipes a half-written turn.
- **Tab titles:** "✍ Your turn · …" on the story page, "(N) Dashboard" on the dashboard.
- **Backend unreachable** now shows `+error.svelte` ("Try again"), not the login page. This fixes the Phase 3 open item; `session.errorCode` is new.
- **Unknown routes** get the same translated error page.
- **Progress bar:** a thin bar at the top while a page loads (fades in after 150 ms).
- **Phone fixes:**
  - dashboard rows wrap;
  - the send button is full width;
  - "It's your turn! ↓" links down to the writing box;
  - the byline is no longer `uppercase` (it turned usernames into "P3_ALİCE" in Turkish).

**Tests:**
- db: turn holder in the list, sharing (idempotent, members only, finished only, token ≠ invite), and the share-token CHECK.
- handlers: the share flow, the public endpoint without a cookie, and no leaked fields.

**Verified in Chrome** (English and Turkish):
- Dashboard: badges, sorting, the pill, and the "(N)" title.
- Fresh after creating a story: the count went 2 → 3 with no poll.
- A poll picked up a join while Bob was typing: draft and focus were kept.
- Backend stopped mid-typing: the stale note appeared, the draft was kept, and the note cleared after a restart.
- Hidden tab (faked `visibilityState`): 0 requests in 25 s, and one at once on return.
- Sending a turn: the title, writing box and pill updated.
- The host's invite box (`CopyLink`); End story → the banner's library link.
- Reader: drop cap, `Intl.ListFormat` byline ("ve" in Turkish).
- Create public link → `/read/<token>` while **logged out**; an unknown token shows the error.
- Share link correct after Back/Forward between two library stories.
- Backend down on load → the error page → Try again recovers.

**Verified at 390 px** (in a 390 px iframe; see pitfalls): dashboard, story page, reader, the public page, and a **real click on Log out** (the Phase 2/3 open item, now done).

**Not clicked through:**
- the empty states (no stories / nothing in progress / empty library);
- the loading bar (local navigation is too fast to see it);
- the Copy buttons' clipboard write.

## Open items / manual steps

- **The backend was restarted by Claude.** The `go run` you had open was stopped (it ran pre-Phase-4 code), and a new one was started in the background. If `go run ./cmd/main.go` says "address already in use", stop the old one first:
  ```sh
  kill $(ss -ltnpH 'sport = :3000' | grep -o 'pid=[0-9]*' | cut -d= -f2)
  ```
- **Test data in the dev DB:**
  - users `P3_Alice`, `P3_Bob`, `P3_Cem` (password `password123`);
  - stories 1, 2 and 4 from before;
  - story 5 "The Lighthouse Keeper's Cat" (finished, **shared**: `/read/4MwVcInqusBmjeL9V_qHSQ`);
  - story 6 "Bob's turn test" (active, 3 members);
  - story 7 "Phase 4 host test" (finished, shared);
  - plus `curl_25031`, `Browser_Tester`, `Phase2_Tester`.

  The Phase 3 cleanup command still works, and deleting a story also removes its share link:
  ```sh
  docker compose exec db psql -U storyteller -c "
    DELETE FROM stories WHERE id IN (SELECT m.story_id FROM story_members m JOIN users u ON u.id = m.user_id
      WHERE lower(u.username) IN ('p3_alice','p3_bob','p3_cem'));
    DELETE FROM users WHERE lower(username) IN ('p3_alice','p3_bob','p3_cem','curl_25031','browser_tester','phase2_tester');"
  ```
- **Browser:** Chrome is logged in as `P3_Alice`, with the interface set to English.

## Notes for Phase 5 (host turn controls)

- **The turn engine assumes positions 1…N with no gaps.** Removing a member breaks that. The places that assume it:
  - `db.AddContribution` advances the turn with `turn_position % <member count> + 1`;
  - `Story.CurrentTurn()` (its "can't happen" comment);
  - the `story_members.position` comment in migration `00003` (don't edit that migration; add a new one).
- **The next turn number is `MAX(turn_number) + 1`** over `contributions`. However skips are recorded, they must keep this sequence intact. Blind mode (Phase 6) has to tell skips apart from written turns.
- **Membership checks are everywhere** (`memberPosition`, the `story_members` join in `ListStoriesForUser`, `GetStoryForMember`). A removed member must fail all of them, while their contributions still resolve to their username.
- **Joining:** `JoinStory` today is "insert at the end, or `alreadyMember`". It must now also handle "removed, may rejoin" and "blocked".

## Notes for Phase 10 (Deploy)

- **Static adapter (SPA fallback):** with `adapter-static`, every route (`/stories/7`, `/library/5`, and especially the **public** `/read/<token>`, which people open cold from a chat message) must fall back to the SPA's `index.html` (`fallback` option), or they 404 on a fresh load.
- **Links are built from the client's origin:** invite and share links use `page.url.origin`. They'll be right automatically once deployed, but a link copied in development points at `localhost`.
- **Same-site cookie (unchanged):** the cookie is `SameSite=Strict`, so the client and API must share a registrable domain (`docs/decisions.md`). The public read endpoint needs no cookie, but everything else does.
- **Polling load:** each open dashboard or story tab makes about 2 small requests every 20 s while visible. That's nothing for a friend group; just don't be surprised by it in the access logs.
- **CI candidates:** `go vet`, `go test` with a Postgres service (`TEST_DATABASE_URL`), `npm run check`, and `npm run lint` (which includes `check-messages.js`).
- **Testing at phone width on this machine:** `resize_window` in Claude in Chrome has no effect (the window manager keeps the size). What works: inject a fixed 390 px `<iframe>` of the same page (same origin, so the login cookie works) and screenshot or zoom it.
- **Killing the backend from a script:** `pgrep -f`/`pkill -f` with a pattern that also appears in the command line kills the calling shell. Find it by port instead (the `ss` command above).
- **Restart after backend edits** (unchanged): a running backend doesn't pick up code changes or new migrations.

## Unchanged from before

- **Tests:**
  - Plain `go test ./...` **skips** the DB tests; set `TEST_DATABASE_URL` (see `CLAUDE.md`).
  - DB tests never delete rows.
  - Handler tests have `newPlayer`, `createStory`, `writeTurn` and `decodeStory`.
- **Every new string** goes in both locale files. Every new API error code goes in four places (constant, `docs/api.md`, `errors.ts`, en+tr).
- **`db.DB` is a package global.** Fiber v2 is kept on purpose.
- **npm 11** blocks esbuild's postinstall, which is harmless.
- **The password manager** is disabled. If buttons seem dead right after signup, it's been re-enabled.
