# API Reference

Base URL (development): `http://localhost:3000`

All request and response bodies are JSON. Authenticated requests rely on the `jwt` httpOnly cookie, so clients must send credentials (`fetch(url, { credentials: 'include' })`).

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

### Error codes

| Code                  | Status | Meaning |
| --------------------- | ------ | ------- |
| `invalid_body`        | 400    | The body isn't valid JSON for this endpoint |
| `password_too_long`   | 400    | The password is over 72 bytes (bcrypt's limit) |
| `invalid_credentials` | 401    | Wrong username or password. The API deliberately doesn't say which |
| `unauthenticated`     | 401    | A protected endpoint was called without a valid login cookie. Log in again |
| `internal_error`      | 500    | Unexpected server error. Details are only in the server log |

## Endpoints

### `POST /api/register`

Creates a user and logs them in.

Request:
```json
{ "username": "alice", "email": "alice@example.com", "password": "secret123" }
```

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "message": "User alice registered successfully" }` + sets `jwt` cookie | Created |
| 400    | `invalid_body` / `password_too_long` | See error codes |
| 500    | `internal_error` | Insert failed. *(Phase 1)* A duplicate username or email will get its own code |

### `POST /api/login`

Request:
```json
{ "username": "alice", "password": "secret123" }
```

| Status | Body | When |
| ------ | ---- | ---- |
| 200    | `{ "success": true, "message": "Authorized" }` + sets `jwt` cookie | Correct credentials |
| 400    | `invalid_body` | Body isn't valid JSON |
| 401    | `invalid_credentials` | Unknown username **or** wrong password. The response is identical in both cases, and takes about as long |
| 500    | `internal_error` | Database or token error |

### The `jwt` cookie

An HS256 JWT signed with `SECRET_KEY`. Its only claims are `sub` (the user ID, as a string), `iat` and `exp` (24 hours). The cookie is `HttpOnly`, `SameSite=Strict`, `Path=/`, `Secure` unless `PRODUCTION=false`, and expires together with the token.

Protected endpoints answer `401 unauthenticated` if the cookie is missing, invalid, expired, from before Phase 1 (no `sub`), or belongs to a deleted user.

### `GET /test/`

Health check. Returns the plain text `Hello!`.

## Planned

- `POST /api/logout`, `GET /api/me` (Phase 1)
- Story, membership, invite and contribution endpoints (Phase 3)
