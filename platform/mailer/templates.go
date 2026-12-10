package mailer

import (
	"bytes"
	htmltemplate "html/template"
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
}

type template struct {
	subject string
	text    *texttemplate.Template
	html    *htmltemplate.Template
}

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

func mustHTML(body string) *htmltemplate.Template {
	t := htmltemplate.Must(htmltemplate.New("layout").Parse(htmlLayout))
	return htmltemplate.Must(t.Parse(body))
}

func Render(kind Kind, to string, data TemplateData) (Message, error) {
	tpl, ok := templates[kind]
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
