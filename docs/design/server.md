# Server

How `internal/server` and `internal/auth` are built.

## Routes

| Path                               | Session | What                                          |
| ---------------------------------- | ------- | --------------------------------------------- |
| `GET /ping`                        | no      | `pong`, `Cache-Control: no-store`             |
| `GET /static/<digest>/...`         | no      | embedded files, cached for a year             |
| `GET /login`, `POST /login`        | no      | login page and form login                     |
| `POST /logout`                     | yes     | logout, 204                                   |
| `GET /api/...`                     | yes     | reads, JSON errors                            |
| `POST`, `PATCH`, `DELETE /api/...` | yes     | writes: also a CSRF token and the same Origin |
| `GET /{path...}`                   | yes     | SPA shell, without a session - to login       |

`<digest>` is a hash of all embedded assets, computed at start; a different
hash answers 404. So the file names in the bundle have no hash, but the cache
is still reset with every build.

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
  or `X-Forwarded-Proto: https` from a proxy; `--auth.secure` sets it
  explicitly). HttpOnly, SameSite=Lax, lifetime `--auth.session-ttl`.
- Value: name, expiry, a random nonce and HMAC-SHA256. The HMAC includes the
  hash of the user's password: changing the password or removing the user from
  the config ends their sessions.
- Sliding expiry: if less than half is left, the response reissues the cookie
  with the same nonce.
- CSRF token = HMAC of the session nonce. It is one for the whole session and
  does not change when the cookie is reissued; the client takes it from
  `GET /api/me`.
- The signing key is `--auth.secret-file` (by default
  `<data-dir>/session.key`), permissions 0600, created at the first start.

## Login

- Rate limiting - by IP and by name, as in scrawl: 5 attempts at once, then one
  every 12 seconds; after 10 failures - a block for 15 minutes. Response 429
  with `Retry-After` and the text "Too many attempts, try again in N min".
- The first login creates a `user_settings` row.
- After login - a redirect to `from`, if it is a path on the same site.

## API errors

Always `{"error": {"code", "message", "field"?}}`. `store` errors are mapped to
codes in one place - `fail` in `internal/server/api.go`:

| Code            | Status | When                                                        |
| --------------- | ------ | ----------------------------------------------------------- |
| `validation`    | 400    | a bad field, unknown JSON fields, invalid settings          |
| `not_owner`     | 403    | a write to a readable category of someone else              |
| `not_found`     | 404    | a missing object, or one the user cannot read               |
| `name_taken`    | 409    | the user already has a category with this name              |
| `lang_locked`   | 409    | the language of a category with words changes               |
| `plan_expired`  | 410    | an import plan is gone or already applied                   |
| `too_large`     | 413    | the body is over the limit                                  |
| `lang_mismatch` | 422    | a word moves or is copied to a category of another language |

## Images

- `POST /api/images` takes a JPEG or WebP up to 512 KB and 1024 px on the
  longest side; the client compresses the image before the upload. A bad image
  is 400 `validation` with the field `image`.
- The WebP size is read from the chunk header (`VP8 `, `VP8L`, `VP8X`), with no
  image library.
- `GET /api/images/{id}` serves an image the user can read, cached for a year
  as `private, immutable`.

## Write responses

Every write response carries `changes` - the rows of this transaction in the
snapshot format (`tx.Changes`), so that the client writes them into the local
copy at once.
