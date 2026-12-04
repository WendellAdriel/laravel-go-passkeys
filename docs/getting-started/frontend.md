# The frontend

- [Introduction](#introduction)
- [Installing the client](#installing-the-client)
- [Adding a passkey](#adding-a-passkey)
- [Signing in](#signing-in)
- [Framework helpers](#framework-helpers)
- [CSRF protection](#csrf-protection)

## Introduction

The package serves the endpoints that Laravel's [`@laravel/passkeys`](https://www.npmjs.com/package/@laravel/passkeys) client calls, with the same paths and JSON responses as the PHP package. You don't need a Go-specific client: every example in the client's README works against a Laravel Go application.

## Installing the client

You may install the client with npm:

```shell
npm install @laravel/passkeys
```

## Adding a passkey

A signed-in user adds a passkey with `register`, giving it a name they will recognize later:

```js
import { Passkeys } from '@laravel/passkeys'

const passkey = await Passkeys.register({ name: 'MacBook Pro' })
// { status: 'passkey-registered', id: '1', name: 'MacBook Pro' }
```

Adding a passkey needs a recent confirmation. Without one, `register` throws an error with status `423`, and the page should ask the user to confirm first. See [Confirming identity](../basics/confirming-identity.md).

## Signing in

A guest signs in with `verify`. The device shows the passkeys it holds for the site, and the response says where to go next:

```js
const { redirect } = await Passkeys.verify({ remember: true })

window.location.href = redirect
```

`remember: true` keeps the user signed in after the session ends, as a "remember me" checkbox does. See [Logging in](../basics/logging-in.md).

## Framework helpers

The client includes hooks for React, Vue, and Svelte, such as `usePasskeyVerify` and `usePasskeyRegister`, with loading and error state and passkey autofill. They call the same endpoints, so they need no changes either. Read their usage in the [client's README](https://github.com/laravel/passkeys#readme).

## CSRF protection

Laravel Go's CSRF middleware sets the `XSRF-TOKEN` cookie, and the client copies its value into the `X-XSRF-TOKEN` header, so the `POST` requests pass the CSRF check without extra setup. If your pages render a `csrf-token` meta tag, the client sends that token in the `X-CSRF-TOKEN` header instead.
