# Overview

- [Introduction](#introduction)
- [How it works](#how-it-works)
- [What the package adds](#what-the-package-adds)
- [Requirements](#requirements)

## Introduction

A passkey is a key pair that the user's device creates for one website. The device keeps the private key behind Face ID, Touch ID, Windows Hello, a PIN, or a security key, and the website stores only the public key. To sign in, the device signs a challenge from the website, and the website checks the signature. The signature only verifies for the site the passkey was created for.

Passkeys for Laravel Go adds passkeys to a [Laravel Go](https://go.laravel.com) application. It ports Laravel's PHP [passkeys server](https://github.com/laravel/passkeys-server) and keeps its routes, responses, and stored data, so the [`@laravel/passkeys`](https://www.npmjs.com/package/@laravel/passkeys) JavaScript client works with either one.

## How it works

Every passkey action is a ceremony of two requests, which the JavaScript client sends for you:

1. The browser asks the application for options. The package answers with a fresh challenge and keeps it in the session.
2. The browser passes the options to the device, which asks the user to unlock it and creates or signs a credential.
3. The browser sends the credential back. The package checks it against the challenge in the session, then stores the passkey, signs the user in, or marks them confirmed.

Each set of options serves one attempt. A second attempt with the same options fails with a "session expired" message, such as "Passkey verification session expired. Please try again.". The client throws that error, and its next call fetches new options.

## What the package adds

When you install the package, it adds:

- A `passkeys` table, whose rows belong to your users and are deleted with them. See [Installation](getting-started/installation.md).
- Seven routes for the JavaScript client to register, log in, confirm, and delete passkeys. See [Routes](reference/routes.md).
- The `RequireConfirmation` middleware, which guards adding and deleting passkeys. See [Confirming identity](basics/confirming-identity.md).
- The `Registered`, `Verified`, and `Deleted` events. See [Events](advanced/events.md).
- A service, reached with `passkeys.From`, that runs the same ceremonies from your own handlers. See [The service API](advanced/service-api.md).

The package runs the WebAuthn checks with [go-webauthn](https://github.com/go-webauthn/webauthn). Like the PHP package, it asks for discoverable passkeys that verify their user, signed with ES256 or RS256, without attestation.

## Requirements

Passkeys for Laravel Go requires Go 1.27.5 or higher and Laravel Go 0.3.0 or higher. Your application needs:

- A user model that implements `auth.Authenticatable` and has an `ID` field: an integer, or text such as a UUID or a ULID.
- Sessions and the `auth.Session` guard for that model on the web middleware group, as the Laravel Go starter applications have.
- An HTTPS `APP_URL` in production. Browsers allow passkeys over plain HTTP only on `localhost`.
