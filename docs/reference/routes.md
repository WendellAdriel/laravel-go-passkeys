# Routes

- [Route list](#route-list)
- [Requests](#requests)
- [JSON responses](#json-responses)
- [Browser responses](#browser-responses)

## Route list

The package registers these routes in the web group unless [`Routes`](../getting-started/configuration.md#settings-in-code) is `false`. The paths and names match laravel/passkeys-server:

| Method | Path | Name | Middleware |
| --- | --- | --- | --- |
| `GET` | `/passkeys/login/options` | `passkey.login-options` | Throttle, guests only |
| `POST` | `/passkeys/login` | `passkey.login` | Throttle, guests only |
| `GET` | `/passkeys/confirm/options` | `passkey.confirm-options` | Signed in, throttle |
| `POST` | `/passkeys/confirm` | `passkey.confirm` | Signed in, throttle |
| `GET` | `/user/passkeys/options` | `passkey.registration-options` | Signed in, throttle, management |
| `POST` | `/user/passkeys` | `passkey.store` | Signed in, throttle, management |
| `DELETE` | `/user/passkeys/{passkey}` | `passkey.destroy` | Signed in, management |

"Guests only" is `auth.RedirectIfAuthenticated`, "signed in" is `auth.Authenticate`, and "management" is [`ManagementMiddleware`](../advanced/routes.md#management-middleware).

## Requests

The `POST` routes read a JSON body:

| Route | Field | Rules |
| --- | --- | --- |
| `passkey.login`, `passkey.confirm` | `credential` | Required. Must have `id`, `rawId`, `type` of `public-key`, and `response`. |
| `passkey.login` | `remember` | Optional boolean. |
| `passkey.store` | `name` | Required, at most 255 characters. |
| `passkey.store` | `credential` | Required, with the same fields as above. |

A missing or invalid field fails with `422` and Laravel's validation messages, such as "The credential.type field is required.".

## JSON responses

Requests that ask for JSON, as the client's do, get these bodies:

| Route | Body |
| --- | --- |
| `passkey.login-options`, `passkey.confirm-options`, `passkey.registration-options` | `{"options": {...}}` |
| `passkey.login` | `{"redirect": "<intended page or PASSKEYS_REDIRECT>"}` |
| `passkey.confirm` | `{"redirect": "<intended page or />"}` |
| `passkey.store` | `{"status": "passkey-registered", "id": "<id>", "name": "<name>"}` |
| `passkey.destroy` | `{"status": "passkey-deleted"}` |

The passkey ID in the `passkey.store` response is a string, as in the PHP package.

## Browser responses

Requests that don't ask for JSON get redirects:

| Route | Response |
| --- | --- |
| `passkey.login`, `passkey.confirm` | A redirect to the same URL as the JSON `redirect`. |
| `passkey.store` | A redirect back, with `passkey-registered` flashed as `status`. |
| `passkey.destroy` | A redirect back, with `passkey-deleted` flashed as `status`. |
