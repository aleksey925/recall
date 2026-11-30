# Server

How `internal/server` and `internal/auth` are built.

## Routes

| Path                               | Session | What                                          |
| ---------------------------------- | ------- | --------------------------------------------- |
| `GET /ping`                        | no      | `pong`, `Cache-Control: no-store`             |
| `GET /static/<digest>/...`         | no      | embedded files, cached for a year             |
| `GET /sw.js`                       | no      | the service worker, `Cache-Control: no-cache` |
| `GET /login`, `POST /login`        | no      | login page and form login                     |
| `POST /logout`                     | yes     | logout, 204                                   |
| `GET /api/...`                     | yes     | reads, JSON errors                            |
| `POST`, `PATCH`, `DELETE /api/...` | yes     | writes: also a CSRF token and the same Origin |
| `GET /{path...}`                   | yes     | SPA shell, without a session - to login       |

Without a session a page redirects to `/login?from=...` and `/api/`
answers 401.

`<digest>` is a hash of all embedded assets, computed at start; a different
hash answers 404. So the file names in the bundle have no hash, but the cache
is still reset with every build. The files are sent as `immutable`, so the
browser does not revalidate each one on every load.

## Protection

- Headers on every response: strict CSP (`script-src 'self'`, nothing inline),
  `nosniff`, `Referrer-Policy: same-origin`,
  `Cross-Origin-Resource-Policy: same-origin`, `X-Frame-Options: DENY`.
- A write needs a session, the `X-CSRF-Token` header and an origin check
  (`http.CrossOriginProtection`: `Sec-Fetch-Site` or `Origin`). Form login
  needs only the origin check.
- JSON body - up to 1 MB, a bigger one - 413 `too_large`. Unknown fields in
  JSON - 400 `validation`.

## Session

- Cookie `recall_session`, on HTTPS - `__Host-recall_session` (HTTPS means TLS
  or `X-Forwarded-Proto: https` from a proxy; `AUTH_SECURE` sets it
  explicitly). HttpOnly, SameSite=Lax, lifetime `AUTH_SESSION_TTL`.
- Value: name, expiry, a random nonce and HMAC-SHA256. The HMAC includes the
  hash of the user's password: changing the password or removing the user from
  the config ends their sessions.
- Sliding expiry: if less than half is left, the response reissues the cookie
  with the same nonce; a request to a path open without a session does not.
- CSRF token = HMAC of the session nonce. It is one for the whole session and
  does not change when the cookie is reissued; the client takes it from
  `GET /api/me`.

## Login

- Rate limiting is described in the README. A refused login answers 429 with
  `Retry-After` and the text "Too many attempts, try again in N min".
- A login creates the `user_settings` row when the user has none.
- After login - a redirect to `from`, if it is a path on the same site.
- `recall hash` reads the password after `Password:` and takes no argument: a
  password on the command line stays in `ps` and in the shell history.

## API errors

Always `{"error": {"code", "message", "field"?}}`. `store` errors are mapped to
codes in one place - `fail` in `internal/server/api.go`; `unauthorized` and
`csrf` come from `internal/auth`:

| Code            | Status | When                                                        |
| --------------- | ------ | ----------------------------------------------------------- |
| `validation`    | 400    | a bad field, unknown JSON fields, invalid settings          |
| `unauthorized`  | 401    | no session                                                  |
| `csrf`          | 403    | a missing or stale CSRF token, or another origin            |
| `not_found`     | 404    | a missing object, or one of another user                    |
| `name_taken`    | 409    | the user already has a category with this name              |
| `lang_locked`   | 409    | the language of a category with words changes               |
| `plan_expired`  | 410    | an import plan is gone or already applied                   |
| `too_large`     | 413    | the body is over the limit                                  |
| `lang_mismatch` | 422    | a word moves or is copied to a category of another language |
| `internal`      | 500    | any other error, written to the log                         |
| `assist_failed` | 502    | the call to the AI service failed                           |

## Images

- The limits of an image are in [vocabulary](../ui/vocabulary.md). A bad image
  is 400 `validation` with the field `image`, one over 512 KB is 413
  `too_large`.
- The WebP size is read from the chunk header (`VP8 `, `VP8L`, `VP8X`), with no
  image library.
- `GET /api/images/{id}` serves an image of the user, cached for a year as
  `private, immutable`.

## Write responses

Every write of the vocabulary, the settings, the actions, undo and the import
apply carries `changes` - the rows of this transaction in the snapshot format
(`tx.Changes`), so that the client writes them into the local copy at once.
