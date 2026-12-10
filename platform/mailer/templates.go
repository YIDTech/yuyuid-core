package mailer

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	"sync"
	texttemplate "text/template"
)

type Kind string

const (
	KindVerify            Kind = "verify"
	KindReset             Kind = "reset"
	KindAlreadyRegistered Kind = "already_registered"
)

type TemplateData struct {
	AppName   string
	Name      string
	ActionURL string
	ForgotURL string
	ValidFor  string
	Extra     map[string]any
}

// TemplateSpec defines a transactional email template that can be registered
// or overridden by downstream projects.
type TemplateSpec struct {
	Subject string
	Text    string
	HTML    string
	RawHTML bool // When true, HTML is parsed standalone instead of wrapped in htmlLayout.
}

type template struct {
	subject string
	text    *texttemplate.Template
	html    *htmltemplate.Template
}

var tplMu sync.RWMutex

const htmlLayout = `<!doctype html><html lang="en"><body style="margin:0;padding:24px;background:#f5f5f5;font-family:Arial,Helvetica,sans-serif;color:#1f1f1f">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">
<table role="presentation" width="100%" style="max-width:520px;background:#ffffff;border-radius:12px;padding:32px" cellpadding="0" cellspacing="0">
<tr><td>{{template "body" .}}
<p style="margin-top:32px;font-size:12px;color:#8c8c8c">This email was sent automatically by {{.AppName}}. If you did not request it, you can safely ignore this message.</p>
</td></tr></table></td></tr></table></body></html>`

const buttonStyle = `display:inline-block;padding:12px 24px;background:#1677ff;color:#ffffff;text-decoration:none;border-radius:8px;font-weight:bold`

var templates = map[Kind]template{
	KindVerify: {
		subject: "Verify your email address",
		text: texttemplate.Must(texttemplate.New("t").Parse(`Hello {{.Name}},

Thank you for registering. Open the link below to verify your email address (valid for {{.ValidFor}}):

{{.ActionURL}}

If you did not create an account, you can ignore this email.
`)),
		html: mustHTML(`{{define "body"}}<h2 style="margin-top:0">Verify your email</h2>
<p>Hello {{.Name}},</p><p>Thank you for registering. Click the button below to verify your email address. This link is valid for {{.ValidFor}}.</p>
<p><a href="{{.ActionURL}}" style="` + buttonStyle + `">Verify email</a></p>
<p style="font-size:13px;color:#595959">Or copy this link into your browser:<br>{{.ActionURL}}</p>{{end}}`),
	},
	KindReset: {
		subject: "Reset your password",
		text: texttemplate.Must(texttemplate.New("t").Parse(`Hello {{.Name}},

We received a request to reset your password. Open the link below (valid for {{.ValidFor}}, single use):

{{.ActionURL}}

If you did not request this, ignore this email. Your password will not change.
`)),
		html: mustHTML(`{{define "body"}}<h2 style="margin-top:0">Reset your password</h2>
<p>Hello {{.Name}},</p><p>We received a request to reset your password. This link is valid for {{.ValidFor}} and can only be used once.</p>
<p><a href="{{.ActionURL}}" style="` + buttonStyle + `">Reset password</a></p>
<p style="font-size:13px;color:#595959">If you did not request this, ignore this email. Your password will not change.</p>{{end}}`),
	},
	KindAlreadyRegistered: {
		subject: "Your account is already registered",
		text: texttemplate.Must(texttemplate.New("t").Parse(`Hello {{.Name}},

Someone (possibly you) tried to register with this email address, which already has an account.

Sign in: {{.ActionURL}}
Forgot password: {{.ForgotURL}}

If this wasn't you, ignore this email. Your account has not changed.
`)),
		html: mustHTML(`{{define "body"}}<h2 style="margin-top:0">Account already exists</h2>
<p>Hello {{.Name}},</p><p>Someone (possibly you) tried to register with this email address, which already has an account.</p>
<p><a href="{{.ActionURL}}" style="` + buttonStyle + `">Sign in</a></p>
<p style="font-size:13px;color:#595959">Forgot your password? <a href="{{.ForgotURL}}">Reset it here</a>. If this wasn't you, ignore this email.</p>{{end}}`),
	},
}

func parseHTML(body string, rawHTML bool) (*htmltemplate.Template, error) {
	if rawHTML {
		return htmltemplate.New("html").Parse(body)
	}
	t, err := htmltemplate.New("layout").Parse(htmlLayout)
	if err != nil {
		return nil, err
	}
	return t.Parse(body)
}

func mustHTML(body string) *htmltemplate.Template {
	t, err := parseHTML(body, false)
	if err != nil {
		panic(err)
	}
	return t
}

// RegisterTemplate compiles and registers (or overrides) an email template for kind.
func RegisterTemplate(kind Kind, spec TemplateSpec) error {
	if kind == "" {
		return fmt.Errorf("mailer: template kind is required")
	}
	txt, err := texttemplate.New("t").Parse(spec.Text)
	if err != nil {
		return fmt.Errorf("mailer: parse text template %q: %w", kind, err)
	}
	htm, err := parseHTML(spec.HTML, spec.RawHTML)
	if err != nil {
		return fmt.Errorf("mailer: parse html template %q: %w", kind, err)
	}
	tplMu.Lock()
	templates[kind] = template{subject: spec.Subject, text: txt, html: htm}
	tplMu.Unlock()
	return nil
}

// MustRegisterTemplate is like RegisterTemplate but panics on error, intended for init().
func MustRegisterTemplate(kind Kind, spec TemplateSpec) {
	if err := RegisterTemplate(kind, spec); err != nil {
		panic(err)
	}
}

func Render(kind Kind, to string, data TemplateData) (Message, error) {
	tplMu.RLock()
	tpl, ok := templates[kind]
	tplMu.RUnlock()
	if !ok {
		return Message{}, ErrUnknownTemplate
	}
	if data.Name == "" {
		data.Name = "there"
	}
	if data.AppName == "" {
		data.AppName = "Our Service"
	}
	var text, html bytes.Buffer
	if err := tpl.text.Execute(&text, data); err != nil {
		return Message{}, err
	}
	if err := tpl.html.Execute(&html, data); err != nil {
		return Message{}, err
	}
	return Message{To: to, Subject: tpl.subject, Text: text.String(), HTML: html.String()}, nil
}
