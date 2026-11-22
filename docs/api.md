# API Reference

Base URL (development): `http://localhost:3000`

All request and response bodies are JSON. 🔒 marks endpoints that need a login. Authenticated requests rely on the `jwt` httpOnly cookie, so clients must send credentials (`fetch(url, { credentials: 'include' })`).

Update this file whenever an endpoint, a request/response shape, or an error code changes.

## Response format

Success:

```json
{ "success": true, "message": "..." }
```

Error:

```json
{ "success": false, "code": "invalid_credentials", "message": "Invalid username or password" }
```

`code` is stable and machine-readable. The frontend should translate it and show the result. `message` is English and only meant for developers.

**Every** response is JSON in this shape, including requests no endpoint handles (unknown path, wrong method) and unexpected failures (a handler returning an unplanned error, or panicking). Those are answered by `handlers.ErrorHandler`, never by Fiber's plain-text default.

### Error codes

| Code                  | Status | Meaning |
| --------------------- | ------ | ------- |
| `invalid_body`        | 400    | The body isn't valid JSON for this endpoint |
| `invalid_username`    | 400    | Username isn't 3–20 characters of `A–Z a–z 0–9 _` |
| `invalid_email`       | 400    | Email address doesn't look valid |
| `password_too_short`  | 400    | The password is under 8 characters |
| `password_too_long`   | 400    | The password is over 72 bytes (bcrypt's limit) |
| `invalid_credentials` | 401    | Wrong username or password. The API deliberately doesn't say which |
| `unauthenticated`     | 401    | A protected endpoint was called without a valid login cookie. Log in again |
| `username_taken`      | 409    | Another account has this username (case doesn't matter) |
| `email_taken`         | 409    | Another account has this email (case doesn't matter) |
| `registration_code_invalid` | 403 | Signup needs the shared code (`REGISTRATION_CODE`), and it's missing or wrong |
| `not_found`           | 404    | No endpoint at this path |
| `method_not_allowed`  | 405    | The path exists, but not for this HTTP method (e.g. `POST /api/me`) |
| `body_too_large`      | 413    | The request body is over the 4 MB limit (rejected before any endpoint runs) |
| `bad_request`         | 4xx    | Any other malformed request the server rejects itself; the status is kept (e.g. 400, 431) |
| `internal_error`      | 500    | Unexpected server error. Details are only in the server log |
| `invalid_title`       | 400    | Story title isn't 1–100 characters after trimming |
| `invalid_limit`       | 400    | `limitType` isn't `word`/`sentence`/`chars`, `limitChars` is missing or outside 10–2000 for `chars`, or is given for another type |
| `story_not_found`     | 404    | No such story, **or you're not a member of it** (deliberately the same answer). Also for a non-numeric story ID |
| `invite_not_found`    | 404    | No story has this invite token |
| `story_finished`      | 409    | The story has ended: it can't be joined or written in any more |
| `contribution_empty`  | 400    | The turn's text is empty after trimming |
| `contribution_too_long` | 400  | The text is over the story's limit (50 characters for a word, 300 for a sentence, or `limitChars`) |
| `contribution_not_one_word` | 400 | A "one word" story got text with whitespace inside |
| `contribution_not_one_sentence` | 400 | A "one sentence" story got text with a line break |
| `not_your_turn`       | 403    | It's another member's turn |
| `not_host`            | 403    | Only the story's host can do this (end it, skip a turn, remove a member, answer an edit request) |
| `turn_taken`          | 409    | The `turn` sent isn't the current turn number: it was already written or skipped (e.g. a double submit) or the page is out of date. Reload the story |
| `story_not_finished`  | 409    | Only finished stories can be shared or downloaded as a PDF |
| `share_not_found`     | 404    | No finished story has this share token |
| `member_not_found`    | 404    | The user to remove isn't a member of the story (any more) |
| `cannot_remove_host`  | 400    | The host tried to remove themselves |
| `join_blocked`        | 403    | The host removed you from this story and blocked you, so its invite link refuses you |
| `invalid_visibility`  | 400    | `visibility` isn't `full`/`blind`, `blindWindow` is missing or outside 1–10 for `blind`, or is given for `full` |
| `contribution_not_found` | 404 | No written part with that turn number that you can see: it doesn't exist, was skipped, or blind mode hides it. Also for a non-numeric `:turn` |
| `not_your_contribution` | 403  | You tried to edit someone else's part. Everyone, the host included, can only edit their own |
| `edit_unchanged`      | 400    | The edit's text (after trimming) is the same as the current text |
| `edit_request_not_found` | 404 | No **pending** edit request with that ID in this story: it was answered, replaced by a newer request, or dropped (blind mode, or the requester was removed). Reload the story |
| `push_unavailable`    | 503    | The server has no VAPID keys, so push notifications can't be turned on |
| `invalid_subscription` | 400   | The push subscription isn't usable: the endpoint isn't an `https://` URL at a known push service (Google `fcm.googleapis.com`, Mozilla `*.push.services.mozilla.com`, Microsoft `*.notify.windows.com`, Apple `*.push.apple.com`; default port, at most 2048 characters), the keys aren't a P-256 public key and a 16-byte secret in base64url, or `locale` isn't `en`/`tr` |

## Endpoints

### `POST /api/register`

Creates a user and logs them in.

Request:
```json
{ "username": "alice", "email": "alice@example.com", "password": "secret123", "code": "tea party" }
```

`code` is the friends' shared sign-up code. It's only checked when the server has one (`REGISTRATION_CODE`), and is ignored otherwise.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "message": "User alice registered successfully", "user": { "id": 1, "username": "alice", "email": "alice@example.com" } }` + sets `jwt` cookie | Created |
| 400    | `invalid_body` / `invalid_username` / `invalid_email` / `password_too_short` / `password_too_long` | Input breaks a rule below. Only the first problem is reported |
| 403    | `registration_code_invalid` | The server has a sign-up code and `code` doesn't match it (surrounding spaces ignored, case matters). Checked after the rules below |
| 409    | `username_taken` / `email_taken` | Already registered, ignoring case |
| 500    | `internal_error` | Database or token error |

Rules (checked in this order, before the password is hashed):
- `username`: surrounding spaces are trimmed, then 3–20 ASCII letters, digits or `_`. Stored with the case as typed ("Alice"), but unique ignoring case.
- `email`: trimmed and lowercased; a plain address (`name@domain.tld`, no display name), at most 254 characters.
- `password`: at least 8 characters and at most 72 bytes. Used exactly as typed (spaces count).

### `POST /api/login`

Request:
```json
{ "username": "alice", "password": "secret123" }
```

The username is trimmed and matched ignoring case, so `alice` logs in to `Alice`.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "message": "Authorized", "user": { "id": 1, "username": "alice", "email": "alice@example.com" } }` + sets `jwt` cookie | Correct credentials |
| 400    | `invalid_body` | Body isn't valid JSON |
| 401    | `invalid_credentials` | Unknown username **or** wrong password. The response is identical in both cases, and takes about as long |
| 500    | `internal_error` | Database or token error |

### `POST /api/logout`

Deletes the `jwt` cookie (sends it back empty, with an expiry in the past and the same `Path`/`SameSite`). No body needed. Works whether or not you're logged in.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "message": "Logged out" }` | Always |

Logout is stateless: a copy of the token taken before logout stays valid until its `exp`.

### `GET /api/me` 🔒

Returns the logged-in user. Clients call it on page load to find out whether someone is logged in.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "user": { "id": 1, "username": "alice", "email": "alice@example.com" } }` | Valid cookie |
| 401    | `unauthenticated` | No valid login (see below) |
| 500    | `internal_error` | Database error |

### The `jwt` cookie

An HS256 JWT signed with `SECRET_KEY`. Its only claims are `sub` (the user ID, as a string), `iat` and `exp` (30 days). The cookie is `HttpOnly`, `SameSite=Strict`, `Path=/`, `Secure` unless `PRODUCTION=false`, and expires together with the token.

Protected endpoints answer `401 unauthenticated` if the cookie is missing, invalid, expired, from before Phase 1 (no `sub`), or belongs to a deleted user.

## Stories

All story endpoints need a login (🔒); without one they answer `401 unauthenticated`. The exceptions are reading a shared story and its PDF (`GET /api/shared/:token` and `/pdf`). Lengths are counted in characters (Unicode code points), not bytes.

### The story object

```json
{
  "id": 7,
  "title": "The dragon's tea party",
  "status": "active",
  "limitType": "chars",
  "limitChars": 280,
  "visibility": "full",
  "blindWindow": null,
  "hiddenCount": 0,
  "host": { "id": 1, "username": "alice" },
  "createdAt": "2026-11-21T16:00:00Z",
  "finishedAt": null,
  "inviteToken": "q3T0xVZ2b9mN1cYpR7kD8w",
  "shareToken": "Zt0mP4yQ8sLx2VbN6cRf1g",
  "members": [
    { "id": 1, "username": "alice", "position": 1 },
    { "id": 2, "username": "bob", "position": 2 }
  ],
  "contributions": [
    { "turn": 1, "author": { "id": 1, "username": "alice" }, "text": "Once upon a time…", "createdAt": "2026-11-21T16:01:00Z", "editedAt": null }
  ],
  "authors": [
    { "id": 1, "username": "alice" },
    { "id": 2, "username": "bob" }
  ],
  "currentTurn": { "number": 2, "userId": 2 },
  "editRequests": []
}
```

- `status`: `active` or `finished`. `finishedAt` is set once finished.
- `limitType`: `word`, `sentence` or `chars`. `limitChars` is only set (not `null`) for `chars`.
- `visibility`: `full` or `blind`, chosen at creation and never changed. `blindWindow` (1–10) is only set (not `null`) for `blind`.
- **Blind mode:** while a `blind` story is active, `contributions` holds only the last `blindWindow` **written** turns (skips don't count), for every member, the host included. `hiddenCount` is how many written turns were left out. The hidden text is never sent by any endpoint. Once the story is finished, `contributions` is the whole story and `hiddenCount` is `0`. For a `full` story it's always `0`.
- `members` are in turn order (`position` 1 is the host). `contributions` are in turn order.
- `members` are only the **current** members. Someone the host removed is no longer listed, but their contributions stay, with their `author`. Positions can therefore have gaps (1, 3, 4); show the list's order rather than the numbers.
- `authors` is the **byline**: the members in turn order, then removed members who wrote at least one turn, in the order they first wrote. Someone who was removed without ever writing (only skipped) isn't in it.
- **Skipped turns are not in `contributions`**, but they do use up a turn number. So `turn` can have gaps (1, 3, 4…), and `currentTurn.number` is the next number after the last written *or skipped* turn.
- `inviteToken` is **only sent to the host, and only while the story is active**; otherwise the field is missing.
- `shareToken` is the public read link's token. It's sent to every member once someone has shared the (finished) story; until then the field is missing. (The example shows both tokens for the sake of the example; a real story never has both, since one needs it active and the other finished.)
- `currentTurn` is the turn to be written next and who writes it, or `null` once the story is finished.
- `editedAt` (on a contribution) is when an edit last changed its text, or `null` if it never was.
- `editRequests` are the edit requests **you** may see, in turn order; always a list (`[]` if none, and always `[]` once the story is finished). See [Edits](#edits).

### `POST /api/stories` 🔒

Creates a story. The caller becomes its host and first member, and takes the first turn.

Request:
```json
{ "title": "The dragon's tea party", "limitType": "chars", "limitChars": 280, "visibility": "blind", "blindWindow": 3 }
```

`title` is trimmed and must be 1–100 characters. `limitChars` (10–2000) is required for `"chars"` and not allowed for `"word"` or `"sentence"`. `visibility` is optional and defaults to `"full"`. `blindWindow` (1–10) is required for `"blind"` and not allowed otherwise. There's no endpoint that changes the mode later.

| Status | Body | When |
| ------ | ---- | ---- |
| 201    | `{ "success": true, "story": { … } }` | Created |
| 400    | `invalid_body` / `invalid_title` / `invalid_limit` / `invalid_visibility` | Input breaks a rule |

### `GET /api/stories` 🔒

The stories you're a member of, newest first, each with whose turn it is, who is in it and how far along it is.

| Status | Body |
| ------ | ---- |
| 200    | `{ "success": true, "stories": [{ "id": 7, "title": "…", "status": "active", "createdAt": "…", "finishedAt": null, "turnHolder": { "id": 2, "username": "bob" }, "members": [{ "id": 1, "username": "alice" }, { "id": 2, "username": "bob" }], "partCount": 16, "lastActivityAt": "…" }] }` (an empty list is `[]`) |

- `turnHolder`: the member who writes the next turn, or `null` once the story is finished. The dashboard compares it with the logged-in user for its "Your turn" badges and the count in the navigation.
- `finishedAt`: set once the story is finished (the library sorts by it).
- `members`: the current members, in turn order.
- `partCount`: how many turns were written (skipped turns don't count).
- `lastActivityAt`: the latest of: the story was created, a turn was written or skipped, a part was edited, the story ended.
- **Finished stories only** also have:
  - `authors`: the byline, as in `GET /api/stories/:id`;
  - `opening`: the start of the first part, on one line, at most 140 characters plus "…", cut at a word break (absent if nothing was written).

  An active story's entry never carries any of its text, so blind mode can't leak through the list.

### `GET /api/stories/:id` 🔒

The whole story, for members only.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` | You're a member |
| 404    | `story_not_found` | No such story, not a member, or `:id` isn't a positive number |

### `POST /api/stories/:id/contributions` 🔒

Writes your turn. Only the member whose turn it is can write, and each turn number is written once.

Request:
```json
{ "turn": 2, "text": "upon a time" }
```

`turn` is the turn number you're writing for (`currentTurn.number` from the story). It's required (≥ 1). If it isn't the current turn any more, the write fails with `turn_taken`: this is what stops a double submit, even for a host who is alone in a story and so always has the turn.

The text is trimmed (and `\r\n` becomes `\n`), then checked against the story's limit:
- `word`: no whitespace inside (punctuation is fine: `dragon,`), at most 50 characters.
- `sentence`: a **soft** rule. No line breaks and at most 300 characters; several sentences ("Dr. Who came. He left.") are accepted.
- `chars`: at most `limitChars` characters. Line breaks are allowed.

| Status | Body | When |
| ------ | ---- | ---- |
| 201    | `{ "success": true, "contribution": { "turn": 2, "author": { "id": 2, "username": "bob" }, "text": "upon a time", "createdAt": "…" } }` | Saved; the turn passes to the next member |
| 400    | `invalid_body` / `contribution_empty` / `contribution_too_long` / `contribution_not_one_word` / `contribution_not_one_sentence` | Bad body (or missing `turn`), or the text breaks the limit |
| 403    | `not_your_turn` | Another member's turn |
| 404    | `story_not_found` | No such story, or not a member |
| 409    | `turn_taken` / `story_finished` | Stale turn number, or the story has ended |

The checks run in this order: membership, finished, the turn number, whose turn it is, and only then the text. So a page that is out of date always hears so (and can refresh) rather than getting a complaint about its text. The state checks run again under the story's row lock when the turn is saved.

### `POST /api/stories/:id/end` 🔒

Ends the story: `status` becomes `finished` and `finishedAt` is set. Afterwards nobody can write in it or join it, and it can't be reopened. Only the host can do this. No body needed.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story, `currentTurn: null`) | Ended |
| 403    | `not_host` | You're a member but not the host |
| 404    | `story_not_found` | No such story, or not a member |
| 409    | `story_finished` | Already ended |

### `POST /api/stories/:id/skip` 🔒

Skips the current turn: it's recorded as skipped (it takes up its turn number but has no text and isn't shown) and the turn passes to the next member. Only the host can do this, for anyone's turn, their own included, and only while the story is active.

Request:
```json
{ "turn": 4 }
```

`turn` is the turn number being skipped (`currentTurn.number`), required (≥ 1). As with contributions, if it isn't the current turn any more the skip fails with `turn_taken`, so a double click never skips two people, and a turn written meanwhile is never skipped. A skipped member whose page still shows their turn gets `turn_taken` when they send it.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story) | Skipped |
| 400    | `invalid_body` | Missing or invalid `turn` |
| 403    | `not_host` | You're a member but not the host |
| 404    | `story_not_found` | No such story, or not a member |
| 409    | `turn_taken` / `story_finished` | Stale turn number, or the story has ended |

### `POST /api/stories/:id/members/:userId/remove` 🔒

Removes a member from the story. Only the host can do this, only while the story is active, and never to themselves.

Request (`block` is required, so the choice is always explicit):
```json
{ "block": false }
```

- `block: false` (**allow rejoining**): the invite link works for them again, and joining adds them at the end of the turn order like anyone else.
- `block: true` (**block**): the invite link answers them `join_blocked` from now on. There's no unblocking yet.

Either way, the removed member loses access at once. The story leaves their dashboard and library, and its endpoints answer them `story_not_found` as if they'd never been a member. Their contributions stay, under their name (`author`, and `authors` for the byline, also on the public page). If it was their turn, the turn passes to the next member (without recording a skip).

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story) | Removed |
| 400    | `invalid_body` / `cannot_remove_host` | `block` missing or not a boolean, or the target is the host |
| 403    | `not_host` | You're a member but not the host |
| 404    | `story_not_found` / `member_not_found` | No such story or not a member yourself; or the target isn't a member (including a non-numeric `:userId`) |
| 409    | `story_finished` | The story has ended |

### Edits

Members can change the text of **their own** parts while the story is active. Nothing can be deleted. The host's edits to their own parts apply at once. Anyone else's edit becomes an **edit request** that the host approves (the text is replaced) or rejects. Turns go on as usual while a request is waiting.

An edit request in `editRequests`:
```json
{ "id": 12, "turn": 2, "requester": { "id": 2, "username": "bob" }, "proposedText": "there was a dragon", "status": "pending", "createdAt": "…", "decidedAt": null }
```

- `status`: `pending`, `approved`, `rejected` or `dropped`. `decidedAt` is set once it isn't pending.
- **Who sees what:** the **host** gets the **pending** requests (to answer them). **Everyone else** gets only **their own** requests, the latest one per part, whatever its status (to see how it was answered). Nobody gets another member's request.
- **One pending request per part.** Sending a new edit for a part that already has a pending request replaces it, under a **new `id`**. Answering the old ID then fails with `edit_request_not_found`, so a host can't approve text they haven't seen.
- **Blind mode:** only visible parts can be edited. If a part leaves the window while its request is pending, the request becomes `dropped`. A request whose part is hidden has `"proposedText": null` (that covers answered ones too: an approved request's text *is* the hidden part), and the host never gets it.
- **Withdrawing:** the requester can take back a pending request (`…/withdraw`, below); it's deleted.
- **Clean-up:** when the story ends, pending requests are dropped (and finished stories have no `editRequests`). When the host removes a member, that member's pending requests are deleted.

### `POST /api/stories/:id/contributions/:turn/edit` 🔒

Edits your own part with turn number `:turn`.

Request:
```json
{ "text": "there was a dragon" }
```

The text is cleaned and checked exactly like a new turn (see `POST /api/stories/:id/contributions`), against the story's limit. For the host the edit applies at once (the part's `text` changes and `editedAt` is set). For anyone else it creates a pending edit request (replacing a pending one for the same part).

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story) | Edited, or request sent |
| 400    | `invalid_body` / `contribution_empty` / `contribution_too_long` / `contribution_not_one_word` / `contribution_not_one_sentence` / `edit_unchanged` | Bad body, the text breaks the limit, or changes nothing |
| 403    | `not_your_contribution` | Someone else's part |
| 404    | `story_not_found` / `contribution_not_found` | No such story or not a member; or no part with that turn you can see |
| 409    | `story_finished` | The story has ended: edits are locked |

The checks run in this order: membership, finished, the part (exists and visible), whose part it is, and only then the text. They run again under the story's row lock when the edit is saved.

### `POST /api/stories/:id/edit-requests/:requestId/approve` 🔒

### `POST /api/stories/:id/edit-requests/:requestId/withdraw` 🔒

The requester takes back their own **pending** edit request before the host answers it. The request is deleted, the same way a newer request for the same part replaces it, so the host no longer sees it. If the requester had an earlier, answered request on that part, their `editRequests` shows that one again. No body needed.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story) | Withdrawn |
| 404    | `story_not_found` / `edit_request_not_found` | No such story or not a member; or no pending request with that ID in this story that you sent (also for a non-numeric `:requestId`) |
| 409    | `story_finished` | The story has ended |

### `POST /api/stories/:id/edit-requests/:requestId/reject` 🔒

The host answers a pending edit request. Approving replaces the part's text with the proposed text and sets its `editedAt`. Rejecting leaves the part as it is. Either way the requester sees the answer in their `editRequests`. No body needed.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { … } }` (the updated story) | Answered |
| 403    | `not_host` | You're a member but not the host |
| 404    | `story_not_found` / `edit_request_not_found` | No such story or not a member; or no pending request with that ID in this story (also for a non-numeric `:requestId`) |
| 409    | `story_finished` | The story has ended |

### `POST /api/invites/:token/join` 🔒

Joins the story with this invite token: you're added **at the end of the turn order**. Whoever's turn it was keeps it. No body needed. The client's `/join/<token>` page calls this when it opens.

Joining a story you're already in is not an error, so opening the link twice is harmless. That also works after the story has finished.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "storyId": 7, "alreadyMember": false }` | Joined, or `alreadyMember: true` if you were already in it |
| 403    | `join_blocked` | The host removed and blocked you |
| 404    | `invite_not_found` | Unknown token |
| 409    | `story_finished` | The story has ended and you're not a member |

Someone the host removed with "allow rejoining" is a newcomer again: they join at the end of the order.

The token is 22 URL-safe characters (16 random bytes, base64url). It never expires, and any number of people can use it. Only the host gets it (the `inviteToken` field of the story).

### `POST /api/stories/:id/share` 🔒

Creates the public read-only link of a **finished** story, or returns the existing one. Any member can do this. A story has at most one link and it never changes, so two members sharing at the same moment get the same token. It can't be turned off. No body needed.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "shareToken": "Zt0mP4yQ8sLx2VbN6cRf1g" }` | Shared (or already was) |
| 404    | `story_not_found` | No such story, or not a member |
| 409    | `story_not_finished` | The story is still active |

The token has the same format as an invite token (22 URL-safe characters), but it's a **different** token: a read link can't be used to join, and an invite link can't be used to read. The client's link is `/read/<shareToken>`.

### `GET /api/shared/:token`

Reads a shared story. **No login needed**: the token is the permission. The answer has only what's needed to read the story: no IDs (of the story or of users), no tokens, no emails, nothing about turns or limits.

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "story": { "title": "…", "createdAt": "…", "finishedAt": "…", "host": { "username": "alice" }, "members": [{ "username": "alice" }, { "username": "bob" }], "authors": [{ "username": "alice" }, { "username": "bob" }], "contributions": [{ "turn": 1, "author": { "username": "alice" }, "text": "Once upon a time…" }] } }` | Found |
| 404    | `share_not_found` | Unknown token (an invite token is unknown here too) |

`authors` is the byline, as in the member's story object: it also names removed members who wrote a turn.

### `GET /api/stories/:id/pdf` 🔒
### `GET /api/shared/:token/pdf`

A **finished** story as a book PDF, for its members (by ID) or for anyone with the share token (no login). The answer is the file itself, not JSON:

- `Content-Type: application/pdf`
- `Content-Disposition: attachment; filename="Cay Partisi.pdf"; filename*=UTF-8''%C3%87ay%20Partisi.pdf`: the title as the file name (`/`, `\` and control characters become `-`). `filename*` has the real title; `filename` is an ASCII spelling for old clients (Turkish letters lose their accents, anything else non-ASCII becomes `-`).
- the member endpoint also sends `Cache-Control: private, no-store`.

The PDF is A5, cream pages, laid out like the library reader: the title, the byline (comma-separated), the finished date as `DD.MM.YYYY` (UTC), `*   *   *`, the text with a drop cap (unless it starts with something other than a letter or digit), page numbers when there's more than one page, and `*   *   *` at the end. It has **no words of its own** (no "Written by", no "The End"), so it's the same in every language, and it never has author colours or edit marks. The font (Newsreader, as in the reader) is embedded; characters it doesn't have, such as Greek, Cyrillic or emoji, are left out.

Errors are JSON, as everywhere:

| Status | Body | When |
| ------ | ---- | ---- |
| 401    | `unauthenticated` | Member endpoint without a login |
| 404    | `story_not_found` | Member endpoint: no such story, or not a member (removed members included) |
| 404    | `share_not_found` | Shared endpoint: unknown token |
| 409    | `story_not_finished` | Member endpoint: the story is still active. This covers blind stories, whose text stays hidden until the end |

## Live updates

### `GET /api/events` 🔒

A [Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events) stream of the logged-in user's live updates. The client opens it with `new EventSource(url, { withCredentials: true })`. It stays open until the client closes it, and the browser reconnects by itself after a dropped connection.

Without a valid login the answer is the usual `401 unauthenticated` JSON, and no stream starts.

**Headers:** `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no` (tells an nginx-style proxy not to hold the events back).

**The stream:**

```
retry: 5000
: connected

data: {"storyId":11,"kind":"turn_written"}

: ping

```

- The first block sets the browser's reconnect delay (5 s) and confirms the connection.
- Each event is a `data:` line with JSON, followed by an empty line. It has **only** `storyId` and `kind`, never any text, names or turn numbers. The page refetches the story through `GET /api/stories/:id` (or the list through `GET /api/stories`), so blind mode and the edit-request rules are applied there, as always.
- `: ping` is a comment line, sent every 25 s, to keep the connection open through proxies and to notice closed tabs. Clients ignore it.
- An event may be missed (a dropped connection, or a client too slow to read 16 waiting events). Since every event only means "refetch", clients should also refetch when they (re)connect.

**Kinds, and who gets them** (every open stream of each listed user; a user who did the action gets it too, for their other tabs):

| `kind` | After | Sent to |
| ------ | ----- | ------- |
| `turn_written` | `POST /api/stories/:id/contributions` | all members |
| `turn_skipped` | `POST /api/stories/:id/skip` | all members |
| `member_joined` | `POST /api/invites/:token/join` (not when already a member) | all members, the newcomer included |
| `member_removed` | `POST /api/stories/:id/members/:userId/remove` | the remaining members **and the removed user** |
| `story_finished` | `POST /api/stories/:id/end` | all members |
| `edit_applied` | the host's own edit, or an approved request | all members |
| `edit_requested` | a member's edit (a new request) | the host and the requester |
| `edit_rejected` | a rejected request | the host and the requester |
| `edit_withdrawn` | a withdrawn request | the host and the requester |

Failed actions send nothing. A request dropped by blind mode or by the end of the story has no event of its own: the requester learns it from the `turn_written` or `story_finished` event's refetch.

## Push notifications

Web Push to the browsers where a user turned notifications on (Settings → "Notifications on this device"). Each browser is one **subscription**. The server stores it and sends encrypted messages to its push service (Google, Mozilla, Apple…). The browser's service worker shows them.

### `GET /api/push/key` 🔒

The server's VAPID public key, which the browser needs to subscribe (`pushManager.subscribe({ applicationServerKey })`).

```json
{ "success": true, "publicKey": "BKL6MJg7qTTvs6WYai3n…" }
```

| Status | Code | When |
| ------ | ---- | ---- |
| 503    | `push_unavailable` | The server has no VAPID keys (push is off, the development default) |

### `POST /api/push/subscribe` 🔒

Turns notifications on for this browser, for the logged-in user. The body is the browser's `PushSubscription.toJSON()` plus the app's language there, which the notifications are worded in:

```json
{
  "endpoint": "https://fcm.googleapis.com/fcm/send/…",
  "keys": { "p256dh": "BNc…", "auth": "tBH…" },
  "locale": "tr"
}
```

Answers `{ "success": true }`. Sending the same endpoint again updates its keys and language. **If another user had it** (someone else used to be logged in on this browser), it moves to this user: a browser gets one account's notifications. The client re-sends it on every load, so a language change or a renewed subscription reaches the server.

| Status | Code | When |
| ------ | ---- | ---- |
| 400    | `invalid_body` | Not JSON |
| 400    | `invalid_subscription` | See the error table: endpoint, keys or locale |
| 503    | `push_unavailable` | Push is off on this server |

### `POST /api/push/unsubscribe` 🔒

Turns notifications off for this browser: `{ "endpoint": "https://…" }`. Answers `{ "success": true }`. Only the user's own subscription is removed; an endpoint they don't have is not an error, so it can be repeated (the client also sends it when logging out).

| Status | Code | When |
| ------ | ---- | ---- |
| 400    | `invalid_body` | Not JSON, or no `endpoint` |

### `POST /api/push/test` 🔒

Sends a test notification (kind `test`) to every browser where the logged-in user turned notifications on, and **waits** for the push services' answers:

```json
{ "success": true, "sent": 1, "gone": 0, "failed": 0 }
```

- `sent`: accepted by the push service (the phone shows it once it's online);
- `gone`: the push service says that subscription no longer exists; it's deleted;
- `failed`: anything else, with the reason in the server log.

All zero means the user has no subscriptions.

| Status | Code | When |
| ------ | ---- | ---- |
| 503    | `push_unavailable` | Push is off on this server |

### What a push carries

The message a browser's service worker receives (encrypted, RFC 8291) is JSON with **no text of its own**:

```json
{ "kind": "turn_written", "storyId": 11, "title": "Dragons", "name": "bob", "locale": "tr" }
```

`title` is the story's title and `name` a username; `locale` is the subscription's language. The service worker words the notification from the client's translations. Story text is never sent, so blind mode holds.

**Kinds, and who gets them.** The person who did the action never gets one about it.

| `kind` | After | Sent to | `name` |
| ------ | ----- | ------- | ------ |
| `your_turn` | a turn written or skipped, or the turn holder removed | the new turn holder | |
| `turn_written` | a turn written | the other members (not the writer, not the new turn holder) | the writer |
| `turn_passed` | a skip, or the turn holder removed | the other members (not the host, not the new turn holder; the skipped player included, the removed one not) | the new turn holder |
| `edit_requested` | a member's edit (a new request) | the host | the requester |
| `edit_approved` / `edit_rejected` | the host's answer | the requester | |
| `story_finished` | `POST /api/stories/:id/end` | every member but the host | |
| `test` | `POST /api/push/test` | the caller | |

Push headers: `TTL` 3 days; `Topic` `turn-<storyId>` for the turn kinds and `story_finished`, `edit-<storyId>` for the edit kinds (a push service keeps only the newest per topic for an offline phone); `Urgency: high` for `your_turn` and `test`.
