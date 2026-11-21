# API Reference

Base URL (development): `http://localhost:3000`

All request and response bodies are JSON. Authenticated requests rely on the `jwt` httpOnly cookie, so clients must send credentials (`fetch(url, { credentials: 'include' })`).

Update this file whenever an endpoint, a request/response shape, or an error code changes.

## Response format

Current handlers mostly respond with:

```json
{ "success": true, "message": "..." }
```

*(planned)* Errors will also include a stable `code` field (e.g. `"username_taken"`) that the frontend can translate.

## Endpoints

### `POST /api/register`

Creates a user and logs them in.

Request:
```json
{ "username": "alice", "email": "alice@example.com", "password": "secret123" }
```

| Status | Body                                                    | When                       |
| ------ | ------------------------------------------------------- | -------------------------- |
| 200    | `{ "success": true, "message": "User alice registered successfully" }` + sets `jwt` cookie | Created |
| 400    | `{ "error": "Invalid request body" }`                   | Body isn't valid JSON      |
| 500    | `{ "success": false, "message": "Failed to register user" }` | Insert failed (including a duplicate username or email) |

### `POST /api/login`

Request:
```json
{ "username": "alice", "password": "secret123" }
```

| Status | Body                                                  | When                    |
| ------ | ----------------------------------------------------- | ----------------------- |
| 200    | `{ "success": true, "message": "Authorized" }` + sets `jwt` cookie | Correct credentials |
| 400    | `{ "success": false, "message": "Invalid request body" }` | Body isn't valid JSON |
| 401    | `{ "success": false, "message": "Wrong Password" }`   | Wrong password          |
| 500    | `{ "success": false, "message": "Failed to get user: ..." }` | Unknown username or DB error *(bug, fixed in Phase 0)* |

### `GET /test/`

Health check. Returns the plain text `Hello!`.

## Planned

- `POST /api/logout`, `GET /api/me` (Phase 1)
- Story, membership, invite and contribution endpoints (Phase 3)
