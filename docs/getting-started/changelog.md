# Changelog

Here's an overview of the features in each release of the package.

## 0.2.1

* Start the application without `PASSKEYS_USER_HANDLE_SECRET` or `APP_KEY`, so `laravel key:generate` can set `APP_KEY` in a new application. Adding a passkey still needs the secret and fails with an error that names both settings. See [#10](https://github.com/WendellAdriel/laravel-go-passkeys/pull/10).

## 0.2.0

* Support Laravel Go 0.3.0, which is now the minimum version.
* **Breaking:** `New`, `From`, and `Passkeys` require a user type that implements `auth.Authenticatable`, as Laravel Go 0.3.0 does for any login. See [Preparing the user model](installation.md#preparing-the-user-model).

## 0.1.1

* Refuse a passkey that a concurrent request already registered with "Unable to register this passkey." instead of a server error. Thanks to [@adrum](https://github.com/adrum) in [#1](https://github.com/WendellAdriel/laravel-go-passkeys/pull/1).

## 0.1.0

* Initial release of Passkeys for Laravel Go.
* Register, log in, confirm, and delete passkeys through the routes that the `@laravel/passkeys` client calls.
* Require a recent confirmation to add or delete passkeys with the `RequireConfirmation` middleware, and mark users confirmed with `MarkConfirmed`.
* Throttle the routes, replace their responses, and refuse logins with `AuthorizeLogin`.
* Run the ceremonies from your own handlers with `RegistrationOptions`, `Store`, `VerificationOptions`, `Verify`, `List`, and `Delete`.
* Dispatch the `Registered`, `Verified`, and `Deleted` events.
* Name each passkey's authenticator, such as iCloud Keychain, with its icon.
* Store passkeys and user handles the way Laravel's PHP passkeys package does, so both can share one database.
