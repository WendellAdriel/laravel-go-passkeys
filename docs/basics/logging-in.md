# Logging in

- [Introduction](#introduction)
- [Signing a guest in](#signing-a-guest-in)
- [Where the user goes next](#where-the-user-goes-next)
- [Remembering the user](#remembering-the-user)
- [When a login fails](#when-a-login-fails)

## Introduction

A user who added a passkey can sign in with it instead of a password. The login routes, `GET /passkeys/login/options` and `POST /passkeys/login`, are open to guests only. A signed-in user who calls them goes to the route named `dashboard`, then `home`, or else `/`.

## Signing a guest in

Call `verify` from your login page:

```js
import { Passkeys } from '@laravel/passkeys'

const { redirect } = await Passkeys.verify()

window.location.href = redirect
```

The package checks the passkey, signs its user in through the `auth.Session` guard, and regenerates the session ID, as a password login does. It also updates the passkey's signature counter and `last_used_at`, and dispatches [`Verified`](../advanced/events.md).

## Where the user goes next

The response sends the user to the page they tried to visit before the `auth.Authenticate` middleware sent them to log in. When no such page is remembered, it sends them to `PASSKEYS_REDIRECT`, which is `/` unless set:

```json
{ "redirect": "https://example.com/billing" }
```

The client reads `redirect` for JSON requests. A request that doesn't ask for JSON, such as a form post, gets a redirect to the same URL instead.

## Remembering the user

Pass `remember` to keep the user signed in after their session ends:

```js
await Passkeys.verify({ remember: true })
```

The package then sets the guard's remember cookie, as `auth.Attempt` does for passwords.

## When a login fails

A passkey that doesn't verify fails with `422 Unprocessable Entity`, and the message is on the `credential` field:

```json
{
  "message": "Passkey not recognized. It may have been removed from your account.",
  "errors": {
    "credential": ["Passkey not recognized. It may have been removed from your account."]
  }
}
```

The client throws an error with that message. The [errors reference](../reference/errors.md) lists every message the package returns. To refuse a passkey that verified, such as one of a suspended account, see [Login checks](../advanced/customizing-responses.md#login-checks).
