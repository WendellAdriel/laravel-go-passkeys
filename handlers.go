package passkeys

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// verification is the input of a login or confirmation.
type verification struct {
	Credential map[string]any `json:"credential"`
	Remember   bool           `json:"remember"`
}

func (f *verification) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Credential, rule.Required))
}

// registration is the input of a new passkey.
type registration struct {
	Name       string         `json:"name"`
	Credential map[string]any `json:"credential"`
}

func (f *registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Credential, rule.Required),
	)
}

func (p *Passkeys[U]) loginOptions(r *web.Request) *web.Response {
	return optionsResponse(p.VerificationOptions(r, nil))
}

func (p *Passkeys[U]) login(r *web.Request) *web.Response {
	form, err := r.Validate[verification]()
	if err != nil {
		return web.Fail(err)
	}
	user, passkey, err := p.Verify(r, nil, marshal(form.Credential))
	if err != nil {
		return web.Fail(err)
	}
	if p.config.AuthorizeLogin != nil && !p.config.AuthorizeLogin(r, user, passkey) {
		return web.Fail(ErrLoginDenied)
	}
	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	if p.config.LoginResponse != nil {
		return p.config.LoginResponse(r, user)
	}

	return redirectResponse(r, intended(r, p.config.Redirect))
}

func (p *Passkeys[U]) confirmationOptions(r *web.Request) *web.Response {
	return optionsResponse(p.VerificationOptions(r, r.User[U]()))
}

func (p *Passkeys[U]) confirm(r *web.Request) *web.Response {
	form, err := r.Validate[verification]()
	if err != nil {
		return web.Fail(err)
	}
	if _, _, err := p.Verify(r, r.User[U](), marshal(form.Credential)); err != nil {
		return web.Fail(err)
	}
	MarkConfirmed(r)

	if p.config.ConfirmationResponse != nil {
		return p.config.ConfirmationResponse(r)
	}

	return redirectResponse(r, intended(r, "/"))
}

func (p *Passkeys[U]) registrationOptions(r *web.Request) *web.Response {
	return optionsResponse(p.RegistrationOptions(r, r.User[U]()))
}

func (p *Passkeys[U]) store(r *web.Request) *web.Response {
	form, err := r.Validate[registration]()
	if err != nil {
		return web.Fail(err)
	}
	passkey, err := p.Store(r, r.User[U](), form.Name, marshal(form.Credential))
	if err != nil {
		return web.Fail(err)
	}

	if p.config.RegistrationResponse != nil {
		return p.config.RegistrationResponse(r, passkey)
	}
	if !r.WantsJSON() {
		return web.Back().With("status", "passkey-registered")
	}

	return web.JSON(map[string]string{"status": "passkey-registered", "id": strconv.FormatInt(passkey.ID, 10), "name": passkey.Name})
}

func (p *Passkeys[U]) destroy(r *web.Request) *web.Response {
	passkey, err := model.FromRoute[Passkey](r, "passkey")
	if err != nil {
		return web.Fail(err)
	}
	if err := p.Delete(r, r.User[U](), &passkey); err != nil {
		return web.Fail(err)
	}

	if p.config.DeletionResponse != nil {
		return p.config.DeletionResponse(r)
	}
	if !r.WantsJSON() {
		return web.Back().With("status", "passkey-deleted")
	}

	return web.JSON(map[string]string{"status": "passkey-deleted"})
}

// optionsResponse answers with the options of a ceremony, in the shape the
// @laravel/passkeys client reads.
func optionsResponse(options json.RawMessage, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]json.RawMessage{"options": options})
}

// redirectResponse sends JSON clients the URL to go to, and browsers there.
func redirectResponse(r *web.Request, to string) *web.Response {
	if r.WantsJSON() {
		return web.JSON(map[string]string{"redirect": to})
	}

	return web.Redirect(to)
}

// marshal returns the credential a form bound as the JSON the browser sent.
func marshal(credential map[string]any) json.RawMessage {
	data, err := json.Marshal(credential)
	if err != nil {
		return nil
	}

	return data
}
