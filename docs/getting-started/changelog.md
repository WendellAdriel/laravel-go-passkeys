# Changelog

Here's an overview of the features in each release of the package.

## 0.3.1

* Share confirmations with Laravel Go's own password confirmation, added in Laravel Go 0.6.0. A user who confirms with `auth.ConfirmPassword` can add and delete passkeys, and a passkey confirmation or `MarkConfirmed` satisfies `auth.RequirePassword`. Before, each one ignored the other's confirmation and answered `423 Locked`. See [Confirming identity](../basics/confirming-identity.md).
* The `auth.password_confirmed_at` session key now holds a `time.Time` instead of a Unix timestamp. Confirmations saved before the upgrade stop counting, so those users confirm once more. If your code or tests write an integer to that key, write a `time.Time` or call `MarkConfirmed` instead.

## 0.3.0

* Support users whose `ID` is text, such as a UUID or a ULID. The `passkeys` table's `user_id` column follows the type of the user model's `ID`. See [Running the migration](installation.md#running-the-migration). Thanks to [@adrum](https://github.com/adrum) in [#12](https://github.com/WendellAdriel/laravel-go-passkeys/pull/12).
* **Breaking:** `Passkey.UserID` is a `string` instead of an `int64`, so it holds any kind of ID. An integer ID appears in base 10, so a `Passkey` encodes `user_id` as `"1"` instead of `1` in JSON. See [Listing a user's passkeys](../basics/managing-passkeys.md#listing-a-user-s-passkeys). The `passkeys` table and user handles of integer IDs don't change, so existing passkeys keep working.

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
