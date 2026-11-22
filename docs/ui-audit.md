# UI/UX audit (Phase 10)

A list of the visual, UX and accessibility problems in the app **as it was before the Phase 10–11 redesign** (2026-11-22). Phase 10 fixes what belongs to the design system, the app shell and login/signup. Phase 11 rebuilds the other pages and works through the rest of this list. Tick an item (`[x]`) when it's fixed, or strike it out with a note if it was decided against.

**How it was made:** Chrome, logged in as `P3_Alice` on the dev data (see `docs/handoff.md`). "390" means a 390×844 same-origin iframe (phone width). "desktop" means the real window, which was 868 px wide at first and 1742 px later; each note says which. Measurements come from JS (`getBoundingClientRect`, computed styles, the WCAG contrast formula). Every page was checked in English, and the longest ones also in Turkish. Nothing was sent, approved, skipped, ended or removed. Screenshots weren't kept; this list is the record.

**Tags:**
- `visual`: how it looks.
- `ux`: how it works or flows.
- `a11y`: accessibility (contrast, focus, tap targets, screen readers).
- `tr`: Turkish text length.

## The biggest problems

| # | Problem | Fixed in |
| - | ------- | -------- |
| 1 | No font of our own. The UI falls back to a system font, which renders monospace-like on Linux. The story is serif, but the writing box is in the UI font, so what you type looks different from how it reads. | 10 (tokens, fonts) |
| 2 | Contrast below WCAG AA: the primary buttons (white on blue-500, 3.68:1) and several gray labels (3.0–4.2:1). | 10 (tokens) |
| 3 | A 146 px, three-row header on phones, with "Signed in as…" cut off. Language and Log out take a whole row. | 10 (shell) |
| 4 | Faint default focus rings and no skip link. Focus drops to `<body>` when an inline confirmation opens. | 10 (components), 11 (pages) |
| 5 | Inconsistent controls: white inputs on a black page next to dark ones, one gray style for harmless and irreversible buttons, and tap targets under 44 px. A `focus:ring-accent` class has no colour behind it. | 10 (components) |
| 6 | Story page on a phone: the writing box is at the fold and moves down as the story grows. The host controls are more than two screens down, and "Done editing" is far below the edit list. | 11 |
| 7 | The story reads as one long paragraph (about 95 characters per line at 868 px). The newest part is marked by colour alone, and the author is shown only on hover. | 11 |
| 8 | Login and signup have no app name or context, and signup's rules aren't shown. | 10 |
| 9 | The two "not found" pages look different, and `/nope` hides the menu even when you're logged in. | 10 (error page), 11 (in-page errors) |
| 10 | Turkish labels make the header wrap at 868 px and fill the phone's member row exactly. | 10 (shell), 11 (story page) |

## Not covered

Phase 11 should look at these when it gets to them:
- Loading states, empty states (no empty dashboard or library was available), and the feedback after sending a turn, approving or rejecting.
- Create-story validation and its error states.
- The join page with a valid token: it joins as soon as it loads.
- The Turkish dashboard at desktop width.
- Native browser validation bubbles in Turkish.

---

## Cross-cutting

- [x] `visual` both: the UI font stack (`ui-sans-serif, system-ui, sans-serif`) falls back to a monospace-looking face, while the story text is `ui-serif, Georgia…` 18px. That gives three looks: mono UI, serif story, and a mono 12px "(edited)" tag inside the serif text. The writing textarea and the edit textarea also use the mono UI font, so what you type looks different from how it will read. *(Phase 10: the UI font is Inter now. The writing and edit boxes move to the serif in Phase 11, with `TextArea serif`.)* *(Phase 11: the writing and edit boxes are serif (TextArea/TextField serif), and "(edited)" is Inter at the meta size.)*
- [x] `visual` both: the page is pure black (`body bg-black`) with gray-900 cards, but text inputs are pure white (title, writing textarea, number fields, login/signup fields). The invite/share link input and the language select are dark (gray-900/800). Inputs look inconsistent, and the white boxes glare on black. *(Phase 11: every input is the dark token field.)*
- [x] `a11y` both: primary buttons are white on blue-500 at 3.68:1 contrast ("Add to the story", "Start a story", "Create story", "Log in", "Approve"). They are 16px bold, which does not count as large text, so they fail the 4.5:1 AA minimum. *(Phase 11: every page uses Button; the legacy classes are deleted.)*
- [x] `a11y` both: gray-500 (rgb 107,114,128) secondary text is below 4.5:1. Turn-order numbers "1." on the blue active row are 3.04:1. "2." and the "Now:" label on gray-900 are 3.67:1. "(edited)" and "… 3 earlier parts are hidden" on the story card are 4.16:1. *(Phase 11: muted is 5.3:1 on canvas and 4.9:1 on raised, checked by the lint.)*
- [x] `ux` 390: the header is `position: static`, 146 px tall (17% of an 844 screen), in three rows: logo / Dashboard+Library / "Signed in as P3_A…" + language select + Log out. "Signed in as P3_Alice" is truncated with an ellipsis.
- [x] `ux` both: the language select and a full "Log out" button are always in the header. They have the same visual weight as the navigation, and on a phone they take a whole header row.
- [x] `a11y` both: many tap targets are under 44 px. Nav links are 33 px tall, the language select 28, Log out and all `.btn` buttons 36, checkboxes and radios 16x16 (radio label rows 24 px tall), "Remove" 60x20, "Edit" (edit mode) 49x24, and inline text links 19–21 px tall ("4 finished stories…", "← Back to the library", "Sign up"). *(Phase 11: buttons, links that act as buttons, radio rows and list rows are 44 px.)*
- [x] `a11y` both: focus is the browser default thin (~1 px) ring. It is visible on the dark background but faint, and on the blue primary button it is just a thin white line. The select's focus only changes its border colour. There is no skip-to-content link (the first Tab goes to the logo).
- [x] `visual` both: buttons use `rounded` (4px) while cards use rounded-md/lg. Every secondary action (Copy link, Skip this turn, End story, Refresh, Edit my parts) uses the same gray `.btn-secondary`, so destructive actions look the same as harmless ones until their confirmation appears. *(Phase 11: rounded-control and rounded-sheet only; End story is a red outline button.)*
- [x] `ux` both: required fields use native browser validation bubbles ("Please fill out this field."), which come in the browser's language and style, not the app's. Seen in English only. In Turkish they would most likely still be in the browser language, but this wasn't tested. *(Phase 10: login and signup check their own fields now. `/stories/new` remains, in Phase 11.)* *(Phase 11: the new-story form checks its own fields too (lib/storyForm.ts).)*

## Dashboard `/`

- [x] `ux` both: each story row shows only the title and a status ("Your turn" / "Waiting for P3_Bob"). There are no members, turn count or last-activity time, so you can't tell which stories are stalled. *(Phase 11: each row also lists the members, the part count and the last activity.)*
- [x] `visual` 390: the status sits right-aligned on most rows but wraps under the title on "Phase 7 blind edits" (row heights 48, 49, 49, **73**, 49, 49 px), because whether it wraps depends on title length. Rows look uneven. The same happens in TR ("Sıradaki: P3_Bob"). *(Phase 11: the status always has its own line.)*
- [x] `visual` both: "Your turn" is a small 12px blue pill. Apart from the pill, your-turn rows look identical to waiting rows. *(Phase 11: your-turn rows get a sage edge and a sage "Your turn" line.)*
- [x] `ux` both: the only way to finished stories on this page is an underlined text link at the bottom, "4 finished stories in the library" (21 px tall). *(Phase 11: a 44 px link with an arrow; the Library is also in the header.)*
- ~~`visual` desktop (868 and 1742): the content is short and the page is mostly empty black below y≈570.~~ *(Phase 11: decided against filling it. The list is centred at `max-w-3xl` and the rows carry more, but a short list is meant to look short.)*

## Story `/stories/11` (Alice is host, her turn, 2 edit requests)

Layout / reachability
- [x] `ux` 390: the writing box is at the fold. The "Write turn 17" label is at y=791 and the textarea starts at about y=815 on an 844 screen, so the textarea is cut off at the bottom of the first screen and "Add to the story" (y=995) needs a scroll. Above it are the 146 px header, title, two banners and the full story, so the box moves further down as the story grows. The "It's your turn! ↓" jump link (y=284) is the only shortcut. *(Phase 11: the writing box is pinned to the bottom of the screen.)*
- [x] `ux` 390: the page is 2003 px tall. Turn order is at y=1127, Edit requests at y=1271, Invite at 1615, and the host controls are at the very bottom: Skip y=1815, End story y=1875, Refresh y=1935. That is more than two screens down, after the invite section. *(Phase 11: turn order, edit requests, the invite and the host tools are in the Story info sheet, one tap from the top.)*
- [x] `ux` desktop 868: single column. Write turn y=458, Turn order y=794, Edit requests y=938, Invite y=1282, Skip y=1442, End y=1502, Refresh y=1562. The page is 1629 px tall. *(Phase 11: Story info is a panel beside the story from lg; below that, a sheet.)*
- [x] `ux` desktop 1742: two columns with a 288 px sidebar (Turn order, Edit requests, Invite, host buttons) that is not sticky. In an 893-tall viewport, Skip is at y=821 and End story (881) and Refresh (941) are below the fold. *(Phase 11: the 320 px Story info panel is sticky, with its own scroll.)*
- [x] `ux` desktop 1742: the banner "2 edit requests are waiting for your answer ↓" points down, but in this layout the requests are in the right sidebar near the top (y=257). *(Phase 11: the notice has a → and opens the sheet, or focuses the requests in the panel.)*
- [x] `visual` desktop 1742: the sidebar is narrow. "writing now" wraps under the "host" "you" badges, the invite URL is cut off in its input, and the proposed edit text wraps after a few words. *(Phase 11: 320 px, and the invite link has a full-width field.)*

Story text
- [x] `visual` both: all parts run together as one serif paragraph with no breaks. At 868 the line is 783 px wide at 18px (about 95+ characters per line), which is too long to read comfortably. At 1742 it is 632 px. *(Phase 11: max-w-prose (about 65 characters a line); still one paragraph, by design: the parts are sentences of one story.)*
- [x] `a11y` both: the newest part is marked only by a dark-blue background (rgb 23,37,84) behind white text, so colour is the only cue. When the part spans two lines, the highlight breaks into ragged blocks (seen on story 12 at 390). *(Phase 11: a sage underline, which also reads well across line breaks.)*
- [x] `ux` both: in normal view, the author and "(edited)" state are only in a hover `title` (e.g. "P3_Alice (edited)"). Touch users can't see them. *(Phase 11: the ¹² toggle at the top shows authors and "(edited)" on any device.)*
- [x] `ux` 390: the "Show who wrote what" checkbox and "Edit my parts" sit under the writing box (y=1059), while the story they change is at about y=400–760. Ticking the box changes content that is off screen. *(Phase 11: the ¹² toggle is at the top, next to the story it changes; Edit my parts is in Story info.)*
- [x] `visual` both: author mode uses light blue and pink text with superscript numbers and a legend. The "(edited)" tags are 12px gray mono inside the serif text. *(Phase 11: the Night author colours, and "(edited)" in the UI font at the meta size.)*

Edit my parts
- [x] `ux` 390: in edit mode the page grows from 2003 to 2757 px. The list starts at y=406 and is 1115 px tall, the writing box is pushed to y=1545, and "Done editing" is at y=1813, more than two screens below the top of the list. *(Phase 11: a sticky "Done editing" bar at the top; the writing box is hidden while editing.)*
- [x] `ux` desktop 868: "Edit my parts" swaps the story for a list of every part. The "Done editing" exit button is at the bottom (y=1644), below the writing box, which is pushed to y=1376. The page grows to 2548 px, and there is no exit or close at the top of the list. *(Phase 11: the exit is at the top and stays in view.)*
- [x] `ux` both: the "Show who wrote what" checkbox disappears while edit mode is on. *(Phase 11: the ¹² toggle stays and colours the author lines.)*
- [x] `visual` both: other people's parts appear in the list with no card or affordance, so the list alternates between card and no card. The "Edit" buttons are small text buttons (49x24). *(Phase 11: every part has the same row, with dividers; Edit is a 44 px button.)*
- [x] `visual` both: the inline edit box uses the mono font and a white background, unlike the serif story it edits. Save/Cancel work and the counter shows "45 / 200". *(Phase 11: the serif story box.)*

Confirmations (Skip / End / Remove)
- [x] `a11y` both: after clicking "Skip this turn", "End story" or "Remove", focus falls to `<body>` (`document.activeElement` = BODY). Keyboard and screen-reader users lose their place and aren't told that a confirmation appeared. *(Phase 11: InlineConfirm moves focus to the question and back.)*
- [x] `ux` desktop 868: "Yes, skip it" appears at y=782–818, where "Skip this turn" was at y=754–790, an 8 px overlap. "Yes, end it" appears at y=842, 28 px below "End story" (814–850), again overlapping. A double-click or a low click can land on the confirm button. At 390 there is no overlap: Skip 656–692 → Yes 704–740, End 716–752 → Yes 784–820, because the question text wraps onto more lines. *(Phase 11: InlineConfirm puts Cancel first, so a double click never lands on Yes.)*
- [x] `ux` both: the host buttons Copy link, Skip this turn, End story and Refresh are separate stacked rows with about 24 px gaps, no "Host" heading, and identical gray styling. "End story" (irreversible) looks the same as "Refresh". *(Phase 11: a "Host tools" heading; End story is a red outline button.)*
- [x] `ux` both: the "Refresh" button is shown even though the page updates live, and nothing says when you would need it. *(Phase 11: removed; the out-of-date notice has Try again.)*
- [x] `visual` both: the Remove confirmation expands inside the member row with two radio options (rejoin / block). It is clear, but the radios are 16 px targets. At 390 their label rows are only 20 px and 40 px tall. *(Phase 11: 44 px radio rows in the question.)*

Edit requests
- [x] `ux` both: the "Now:" text is struck through in gray, followed by "Proposed:". Nothing highlights what changed (e.g. the added ", please"), so small edits are hard to spot. *(Phase 11: a word diff: removed words struck through, added words underlined in sage.)*
- [x] `a11y` both: the "Now:" label and struck-through text are gray-500 on gray-900 (3.67:1). *(Phase 11: muted on raised (4.9:1).)*

Writing box / invite
- [x] `ux` both: "Add to the story" is enabled while the textarea is empty (`disabled=false`, no `maxlength`). The "0 / 200" counter is small, right-aligned and gray. *(Phase 11: disabled until there is text that fits; the counter is under the box.)*
- [x] `ux` both: Copy link only changes its own label to "Copied!" for 2 s. If clipboard access fails, nothing happens: the catch in `client/src/components/CopyLink.svelte` swallows the error with no message. *(Phase 11: it says Copied, or asks to copy by hand and selects the link.)*
- [x] `visual` 390: "Started by P3_Alice · Each turn: Up to 200 characters" (12px gray) wraps onto two lines. *(Phase 11: moved to Story info; the limit is in the writing box label.)*

## Story `/stories/12` (blind, waiting for Bob)

- [x] `ux` both: "Waiting for P3_Bob to write turn 6." is plain text with the same weight as the other banners. Nothing says there is nothing to do now. *(Phase 11: plus "The page updates by itself when it is written.")*
- [x] `ux` both: the host's "Skip this turn" has the same label whether it skips your own turn or Bob's. Here it skips Bob, but the button doesn't name him. *(Phase 11: "Skip P3_Bob's turn" / "Skip my turn".)*
- [x] `a11y` both: "… 3 earlier parts are hidden" is italic gray-500 at 4.16:1. *(Phase 11: muted (5.3:1).)*
- [x] `visual` 390: the title "Phase 7 blind edits" wraps onto two lines at 30px. The 2-line newest-part highlight breaks raggedly. The page is 1248 px tall and Skip is at y=1060. *(Phase 11: 28 px serif title, underline instead of the highlight, host tools in Story info.)*

## Create story `/stories/new`

- [x] `ux` both: the hint "A soft rule: the app only stops line breaks and very long texts." sits under the third radio ("A number of characters") but describes the selected "One sentence" option, so it reads as if it belongs to the wrong option. *(Phase 11: each option has its own description under it.)*
- [x] `ux` both: choosing "A number of characters" replaces that hint with a "Characters per turn (10–2000)" field and pushes the visibility section down about 37 px. A click aimed at "Blind" during the audit landed on "Full". *(Phase 11: the number fields are always shown under their option, enabled only when it is picked, so nothing moves.)*
- [x] `visual` desktop: the form is a narrow 448 px column on the left, with white inputs and a small left-aligned "Create story" button. There is no Cancel/Back link. *(Phase 11: dark inputs, a Cancel link, the main button on the right (on top and full width on a phone).)*
- [x] `a11y` 390: the radio rows are clickable (they are wrapped in labels) but only 24 px tall. *(Phase 11: 44 px rows.)*
- Not tested: validation and the error state on submit (the form wasn't submitted).

## Library `/library`

- [x] `ux` both: cards show only the title (serif) and a finished date (mono, gray). There are no authors, length or opening line to tell stories apart. *(Phase 11: the byline, the opening line and the part count too.)*
- [x] `visual` both: the date format differs between pages: "Nov 21, 2026" on the cards and "November 21, 2026" in the reader. In TR both are localized ("21 Kas 2026" / "21 Kasım 2026"). *(Phase 11: both use the long format.)*
- [x] `visual` desktop 868: two columns of cards. 390: one column. No overflow. *(Phase 11: kept.)*

## Reader `/library/5`

- [x] `visual` desktop 868: ticking "Show who wrote what" makes the page tall enough to scroll, the scrollbar appears, and the whole card jumps left by about 8 px (half the scrollbar width; measured from a scaled screenshot). `scrollbar-gutter: stable` would prevent this. At 390 there is no jump. *(Phase 11: scrollbar-gutter: stable on html.)*
- [x] `ux` 390: "Show who wrote what", "Download PDF" and "Share it" are all below the card (checkbox row at y=854, Share at y=962), out of sight while reading the top. *(Phase 11: all in a row above the card.)*
- [x] `a11y` both: "← Back to the library" is a 19 px tall text link. The ⁂ ornament is 2.43:1 (decorative, minor). *(Phase 11: 44 px; the ⁂ stays decorative.)*
- [x] `ux` both: the share link is shown as a raw URL in an input with a "Copy link" button, the same as invites, with the same silent failure when copying fails. *(Phase 11: behind a Share it button; CopyLink reports a failed copy.)*

## Public share `/read/4MwVcInqusBmjeL9V_qHSQ`

- [x] `ux` both: the header is only "StoryTeller" plus the language select, even when logged in. There is no Dashboard/Library link. *(Phase 11: a Dashboard link when logged in.)*
- [x] `visual` both: the footer call-to-action "Write stories together with your friends on StoryTeller." is a small underlined gray link (19 px tall). *(Phase 11: a 44 px link in ink with a sage underline.)*
- 390: fits on one screen (844), no overflow. Same book card as the reader.

## Error pages

- [x] `visual` both: the two not-found pages look different. `/stories/99999` keeps the full app header and shows a left-aligned red sentence ("This story doesn't exist, or you're not a member of it.") with an underlined text link. `/nope` drops the nav (logo + language only, even when logged in) and shows a centered red sentence with a gray button "Go to the start page". *(Phase 11: in-page errors use PageError, which looks like the error page.)*
- [x] `ux` both: `/nope` says "That page or action doesn't exist." The word "action" is odd for a mistyped URL. Both pages show "not found" in red error text with no heading. *(Phase 10: `/nope` has a heading and its own text. The in-page errors like `/stories/99999` remain, in Phase 11.)* *(Phase 11: the in-page errors have a heading too (PageError).)*
- [x] `ux` both: `/join/not-a-real-token` (bad token) shows a red sentence and a "Back to the dashboard" text link, in the same style as the story not-found page. Seen in TR ("Bu davet bağlantısı çalışmıyor. Tamamını kopyaladığından emin ol."). The EN string in `en.json` is "This invite link doesn't work. Check that you copied all of it." *(Phase 11: PageError with "Couldn't join the story", and Loading while joining.)*
- [x] `visual` 390: `/stories/99999` keeps the 146 px three-row header with the red sentence wrapping onto two lines. `/nope` has a slim header (logo + language), a centered red sentence over two lines and a button. No overflow on either. *(Phase 10: the header is one row everywhere. The in-page error itself remains, in Phase 11.)* *(Phase 11: PageError, in the one-row shell.)*
- Join page with a valid token: not opened. It POSTs a join as soon as it loads (`(app)/join/[token]/+page.svelte`), so opening it would change data.

## Login `/login` and Signup `/signup`

- [x] `ux` both: no branding or context. The page has only a "Log in" heading (no app name, no logo, no line about what StoryTeller is) and a language select alone in the top-right corner. A friend arriving from an invite link sees nothing about the invite.
- [x] `visual` both: the form is vertically centered, so when "Wrong username or password." appears the whole form shifts up (about 15 px, estimated from a scaled screenshot).
- [x] `a11y` both: the error has `role="alert"`, red-400 text under the password field, and focus stays in the password field. The inputs don't get `aria-invalid`, and the wrong password stays in the field.
- [x] `ux` both: submitting empty fields shows the browser's native bubble ("Please fill out this field."), which is not in the app's style or language.
- [x] `ux` both (signup): the rules (username 3–20 characters, `[A-Za-z0-9_]`, password at least 8 characters) are only HTML attributes, with no visible hints. A rule-breaking username will get the browser's generic "match the requested format" message.
- ~~`ux` desktop: opening `/login` while logged in, the URL stays on `/login` for under a second before the client redirects to `/` (whether the form flashes wasn't checked).~~ *(Phase 11: checked, nothing to fix. `(auth)/+layout.ts` waits for `/api/me` before rendering, so the form never shows; the address changes once that answers.)*
- 390: the login form starts at y=326 and the signup form spans y=242–618. No overflow.

## Turkish (length)

- [x] `tr` desktop 868: the header wraps to two rows (106 px vs 61 px in EN). "P3_Alice olarak giriş yapıldı" + "Türkçe" + "Çıkış yap" move to a second line under the nav.
- [x] `tr` 390: the header stays 146 px and "P3_Alice olarak giriş yapıldı" is cut to "P3_Alice olar…".
- [x] `tr` 390 story 11: the current-turn row "1. P3_Alice kurucu sen şu an yazıyor" fills the row exactly (status ends at x=348 in a row ending at x=360 with 12 px padding). Any longer username would wrap or clip. *(Phase 11: the row wraps, and the panel is wider.)*
- [x] `tr` desktop 1742: in the sidebar, "şu an yazıyor" wraps under the "kurucu" "sen" badges. *(Phase 11: the panel is 320 px; wrapping is allowed.)*
- [x] `tr` 390: "Parçalarımı düzenle" drops below the "Kimin ne yazdığını göster" checkbox, and "Hikâye başlat" wraps below the "Ana sayfa" heading. Both are acceptable, but the layout differs from EN. *(Phase 11: it is in Story info now; "Hikâye başlat" fits next to the heading at 390 px in TR.)*
- [x] `tr` both: browser validation bubbles are probably not translated (see Cross-cutting; not tested in TR). *(Phase 10: login and signup no longer use them. `/stories/new` remains.)* *(Phase 11: no form uses them any more.)*
- No horizontal overflow on any TR page measured (scrollWidth = clientWidth).

## Good, keep

- Tab titles carry state: "(3) Dashboard · StoryTeller" and "✍ Your turn · Phase 7 edits", plus the nav badge with screen-reader text "(3 stories are waiting for you)".
- The dashboard sorts your-turn stories first.
- The "It's your turn! ↓" and "2 edit requests… ↓" jump links (just fix the arrow direction for the sidebar layout).
- Inline confirmations instead of browser dialogs, with clear consequences ("Nobody can write in it after this, and it can't be undone."). The Remove confirmation offers rejoin/block.
- Author mode is not colour-only: superscript numbers plus a legend, on both the story page and the reader.
- The blind-mode explainer banner ("🙈 Earlier parts are hidden until the story ends…") and "… 3 earlier parts are hidden".
- The book-style reader: cream page, serif text, drop cap, ⁂ divider, "❦ The End", byline "Written by…", localized dates.
- Good semantics: radios wrapped in labels, `autocomplete` on login/signup, `role="alert"` errors, and Remove has an `aria-label` naming the member (`story_remove_label`: "Remove {username} from the story"; seen in TR as "P3_Bob kullanıcısını hikâyeden çıkar").
- The top page-loading bar respects reduced motion.
- No horizontal overflow at 390 on any page checked, in EN or TR.

