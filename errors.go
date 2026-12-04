package passkeys

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// The errors the package returns for passkeys it refuses. Compare them with
// errors.Is.
var (
	// ErrInvalidCredential is a credential the browser sent in a shape that
	// isn't a passkey's.
	ErrInvalidCredential = &Error{Message: "Invalid credential format."}
	// ErrRegistrationExpired is a registration whose options the session no
	// longer has, such as a second attempt with the same options.
	ErrRegistrationExpired = &Error{Message: "Passkey registration session expired. Please try again."}
	// ErrVerificationExpired is a verification whose options the session no
	// longer has.
	ErrVerificationExpired = &Error{Message: "Passkey verification session expired. Please try again."}
	// ErrRegistrationFailed is a new passkey that doesn't answer its options,
	// such as one created for another site.
	ErrRegistrationFailed = &Error{Message: "Unable to register passkey. Please try again."}
	// ErrAlreadyRegistered is a passkey that's registered already.
	ErrAlreadyRegistered = &Error{Message: "Unable to register this passkey."}
	// ErrNotRecognized is a passkey that no user has, or that belongs to a
	// user other than the one verifying.
	ErrNotRecognized = &Error{Message: "Passkey not recognized. It may have been removed from your account."}
	// ErrVerificationFailed is a passkey whose signature doesn't verify.
	ErrVerificationFailed = &Error{Message: "Unable to verify passkey. Please try again."}
	// ErrUnusable is a passkey whose authenticator returns another user
	// handle than the one it registered, which some platforms do.
	ErrUnusable = &Error{Message: "This passkey can no longer be used. Please remove it from your account and register a new one."}
	// ErrLoginDenied is a login that [Config.AuthorizeLogin] turned away.
	ErrLoginDenied = &Error{Message: "Unable to sign in with this account."}
	// ErrNotOwner is a passkey that a user tried to delete but doesn't own.
	// It renders as 403 Forbidden.
	ErrNotOwner = &web.Error{Status: http.StatusForbidden}
)

// Error is a passkey the package refuses. A handler that fails with it
// answers as a failed form does: JSON clients get a 422 with the message on
// the credential field, and browsers go back with it.
type Error struct {
	Message string
}

// Error returns the message.
func (e *Error) Error() string {
	return e.Message
}

// StatusCode returns [http.StatusUnprocessableEntity] (422).
func (e *Error) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// As lets errors.As read e as a [*web.InputError] on the credential field,
// which is how Laravel renders it.
func (e *Error) As(target any) bool {
	input, ok := target.(**web.InputError)
	if ok {
		*input = &web.InputError{Fields: validation.Errors{{Field: "credential", Messages: []string{e.Message}}}}
	}

	return ok
}
