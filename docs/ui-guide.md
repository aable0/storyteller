# UI guide

How to build UI in StoryTeller so it stays consistent. The look ("Night": dark, warm, editorial) and why it was chosen are in `docs/decisions.md`. The colour values are in `client/tokens.js`, and the components are in `client/src/components/ui/` (listed in `docs/architecture.md`). Every new page or component follows this guide. If it needs something the guide doesn't cover, extend the system (a token, a component, a rule here) instead of working around it in one page.

## The look in one paragraph

Warm charcoal page, off-white text, one sage accent for "this is yours / this is where you are", and a separate red for "this can't be undone". Stories and titles are in Newsreader (serif); the interface is in Inter. Structure comes from spacing and thin dividers, not from boxes: no pills, no card around every list, no shadows except on things that float. Dark only.

## Colours

Use the token classes. Tailwind's own palette (`gray-900`, `stone-500`…) is only for the reader's light "paper" page (`StoryReader.svelte` and the paper author colours in `authorColours.ts`); nothing else uses it.

| Token | Use it for | Don't |
| --- | --- | --- |
| `bg-canvas` | the page | |
| `bg-raised` | things above the page: the writing bar, sheets, menus, a `Panel` | as a card behind every section |
| `bg-hover` | hover/pressed rows and buttons | with `text-muted` on it (4.4:1, fails AA) |
| `border-line` | dividers, quiet edges | as the only edge of a control (too faint) |
| `border-field` | edges of inputs and outline buttons | |
| `text-ink` | main text; `bg-ink` is the primary button | |
| `text-muted` | secondary text: metadata, hints, inactive navigation | on `bg-hover`; for anything you must read to act |
| `accent` (sage) | your turn, the current page, focus, links' underline | to decorate; for errors |
| `danger` | errors, and the final "Yes" of what can't be undone | for "your turn" or emphasis |
| `warning` | soft warnings: out of date, "more than one sentence" | for errors |
| `author-1…8` | "who wrote what" only (`authorColours.ts`) | for anything else |

Text on a filled `accent`, `danger`, `warning` or `ink` background is `text-canvas`.

**Contrast:**
- Every combination the UI uses is in `client/scripts/check-contrast.js`, and `npm run lint` fails if one drops below WCAG AA (4.5:1 for text, 3:1 for control edges and the focus ring).
- **A new token or a new text-on-background combination goes into that script** in the same change.

**Colour is never the only cue:**
- the newest part gets an underline;
- authors get numbers and a legend;
- errors are text;
- the current page has `aria-current` and an underline, not only a colour.

## Type

| Class | Size | For |
| --- | --- | --- |
| `font-serif text-title font-semibold` | 28 px | page and story titles (`h1`) |
| `font-serif text-story` | 18 px / 1.7 | story text, and the boxes you write it in (`TextArea serif`) |
| `text-base` | 16 px | body text, inputs (never smaller: iPhone Safari zooms into inputs under 16 px) |
| `text-control` | 15 px | buttons, field labels, navigation |
| `text-sm` | 14 px | hints, notices, secondary lines |
| `text-meta` | 13 px | metadata only (dates, "Started by…"), never buttons or labels |

- **Left-aligned,** apart from the odd centred empty state.
- **Story text stays under about 70 characters a line** (`max-w-prose`, or the layout's width).
- **Sentence case everywhere.** No all-caps labels.

## Spacing and shape

- **Page gutter:** 20 px (`px-5`). Content width is `max-w-5xl` for app pages and `max-w-sm` for single forms.
- **Space with gaps,** not margins on each child: `space-y-*`, `gap-*`.
- **Corners:** `rounded-control` (10 px) for buttons and inputs, `rounded-sheet` (16 px) for sheets, menus and panels, `rounded-full` for badges and avatars. Nothing else.
- **Shadow:** `shadow-float`, only on things that float over the page (menus, sheets).
- **Tap targets are at least 44 px** (`min-h-11`), including text links that act as buttons.

## Which component

| Need | Use |
| --- | --- |
| The one main action of a screen or form | `Button variant="primary"` (one per form; `wide` on phone forms) |
| Other actions | `Button` (secondary); `ghost` inside lists and menus |
| The button that opens an `InlineConfirm` for something that can't be undone (End story) | `Button variant="danger-outline"` (through `triggerVariant`) |
| A link that looks like a button | `Button href=…` |
| A text input | `TextField` (label always; `labelHidden` only when the context names it, e.g. the language menu). `serif` for story text (a one-word turn) |
| A number | `TextField inputmode="numeric"`, checked by the form like any other field (no `type="number"`: its native checks and spinner don't follow these rules) |
| One choice out of a few | `RadioGroup`: each option's description sits under it; `extra` for a field that belongs to one option, always shown so nothing moves |
| Something that turns on and off in place (the ¹² "who wrote what") | `ToggleButton` (`aria-pressed`) |
| A setting that takes effect at once (Settings: notifications) | `Switch` (`role="switch"`): the label and description on the row, the parent sets `checked` once the change has happened |
| A link to copy (invite, share) | `CopyLink`: says "Copied", or asks to copy by hand when the browser refuses |
| Multi-line text | `TextArea`, with `serif` for story text and `counter` for limits |
| A drop-down | `Select` |
| Anything that changes a story for everyone or can't be undone (end, skip, remove) | `InlineConfirm`, never `confirm()` or a modal |
| Extra content next to a page: details, tools (Story info) | `Sheet`: a bottom sheet on phones, a sticky side panel from `lg`. One copy, hidden rather than removed, so the controls inside keep their state |
| A problem with one field | that field's `error` prop |
| A message about the page or the whole form | `Notice` (`error`, `warning`, `success`, `info`) |
| A count or a short tag | `Badge` (filled tones only for what needs the user) |
| Something that must stand apart from the page | `Panel`, sparingly |
| An empty list | `EmptyState`: what will appear, and how to add the first one |
| Waiting for data | `Loading` |
| A page whose data couldn't load (not found, server down) | `PageError`, with a way back (and "Try again" when the server couldn't be reached) |

Plain links in running text: `text-ink underline decoration-accent decoration-2 underline-offset-4`, with `min-h-11 inline-flex items-center` when they stand alone.

## Behaviour rules

- **Errors and messages are translated:**
  - keep the error *code* in state and show `errorMessage(code)`;
  - every string goes in `messages/en.json` and `tr.json`;
  - forms check their fields themselves (`novalidate`) with the server's rules and codes, and move focus to the first problem (see `lib/authForms.ts`).
- **Focus:**
  - the global `:focus-visible` outline is never removed;
  - text inputs show focus with their border instead;
  - when something opens in place, focus moves into it, and when it closes, focus goes back to what opened it (`InlineConfirm` and `AccountMenu` do this).
- **When the focused control disappears** (its row was removed, the story ended), move focus to something nearby that stays, such as the list's heading (with `tabindex="-1"`), never to the page's top. The story page does this after approve/reject, remove and end.
- **Busy:** a button whose action is running gets `busy` (disabled and `aria-busy`). Pages that auto-refresh also pause while it's set (the `bind:busy` pattern on the story page).
- **Announcements:**
  - errors use `role="alert"`;
  - "out of date" and "done" messages use `role="status"`;
  - quiet info isn't announced.
- **Motion:** only to show what changed after an action, and always with `motion-reduce:` fallbacks.
- **A space at the end of an element is dropped by Svelte** (`<span class="sr-only">added: </span>` renders "added:"). Write it as an expression: `{label + ' '}`.
- **Tailwind class names are written out in full** in the source. Names built at runtime (`` `text-${hue}-300` ``) produce no CSS. One class per property: two font sizes or two paddings on one element are decided by Tailwind's CSS order, not by the order you wrote them (see `ui/styles.ts`).

## Before calling a page done

1. **At about 390 px wide** (phone) and on desktop. On this dev machine, `resize_window` doesn't work: inject a fixed 390 px same-origin `<iframe>` of the page.
2. **In Turkish too:** Turkish labels are often longer. Check nothing wraps badly, truncates or scrolls sideways.
3. **With the keyboard only:**
   - every control reachable in order, with a visible focus;
   - every input labelled;
   - Escape closes what opened.
4. `npm run check`, `npm run lint` (translations and contrast), `npm test`.
5. If it fixes something in `docs/ui-audit.md`, tick it there.
