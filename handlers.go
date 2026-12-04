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

// credential is a public key credential as the browser sends it.
type credential struct {
	ID                      string         `json:"id"`
	RawID                   string         `json:"rawId"`
	Type                    string         `json:"type"`
	Response                map[string]any `json:"response"`
	AuthenticatorAttachment string         `json:"authenticatorAttachment,omitempty"`
	ClientExtensionResults  map[string]any `json:"clientExtensionResults,omitempty"`
}

// rules returns the rules of c, a form's credential field, as Laravel's
// passkeys package checks it.
func (c *credential) rules() []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(c, rule.Required),
		rule.Field(&c.ID, rule.Required),
		rule.Field(&c.RawID, rule.Required),
		rule.Field(&c.Type, rule.Required, rule.In("public-key")),
		rule.Field(&c.Response, rule.Required),
	}
}

// json returns c as the JSON the browser sent. Encoding strings and maps
// decoded from JSON can't fail.
func (c *credential) json() json.RawMessage {
	data, _ := json.Marshal(c)

	return data
}

// verification is the input of a login or confirmation.
type verification struct {
	Credential credential `json:"credential"`
	Remember   bool       `json:"remember"`
}

func (f *verification) Rules() validation.Rules {
	return validation.For(f, f.Credential.rules()...)
}

// registration is the input of a new passkey.
type registration struct {
	Name       string     `json:"name"`
	Credential credential `json:"credential"`
}

func (f *registration) Rules() validation.Rules {
	return validation.For(f, append(f.Credential.rules(), rule.Field(&f.Name, rule.Required, rule.Max(255)))...)
}

func (p *Passkeys[U]) loginOptions(r *web.Request) *web.Response {
	return optionsResponse(p.VerificationOptions(r, nil))
}

func (p *Passkeys[U]) login(r *web.Request) *web.Response {
	form, err := r.Validate[verification]()
	if err != nil {
		return web.Fail(err)
	}
	user, passkey, err := p.Verify(r, nil, form.Credential.json())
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
	if _, _, err := p.Verify(r, r.User[U](), form.Credential.json()); err != nil {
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
	passkey, err := p.Store(r, r.User[U](), form.Name, form.Credential.json())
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
