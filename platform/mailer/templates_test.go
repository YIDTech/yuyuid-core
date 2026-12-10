package mailer

import (
	"strings"
	"testing"
)

func TestRegisterTemplateCustomAndOverride(t *testing.T) {
	const kindCustom Kind = "custom_welcome"

	if err := RegisterTemplate(kindCustom, TemplateSpec{
		Subject: "Welcome!",
		Text:    "Hi {{.Name}}, code={{index .Extra \"code\"}}",
		HTML:    `{{define "body"}}<p>Hi {{.Name}}, code={{index .Extra "code"}}</p>{{end}}`,
	}); err != nil {
		t.Fatalf("RegisterTemplate custom: %v", err)
	}

	msg, err := Render(kindCustom, "budi@example.test", TemplateData{
		AppName: "Yuyuid",
		Name:    "Budi",
		Extra:   map[string]any{"code": "XYZ123"},
	})
	if err != nil {
		t.Fatalf("Render custom: %v", err)
	}
	if msg.Subject != "Welcome!" || !strings.Contains(msg.Text, "XYZ123") || !strings.Contains(msg.HTML, "XYZ123") {
		t.Fatalf("unexpected custom message: %+v", msg)
	}

	// Override an existing core template and restore afterward.
	tplMu.RLock()
	orig := templates[KindVerify]
	tplMu.RUnlock()
	t.Cleanup(func() {
		tplMu.Lock()
		templates[KindVerify] = orig
		tplMu.Unlock()
	})

	if err := RegisterTemplate(KindVerify, TemplateSpec{
		Subject: "Project Verify",
		Text:    "Verify at {{.ActionURL}}",
		HTML:    `<p>Verify <a href="{{.ActionURL}}">now</a></p>`,
		RawHTML: true,
	}); err != nil {
		t.Fatalf("RegisterTemplate override: %v", err)
	}

	msg, err = Render(KindVerify, "budi@example.test", TemplateData{ActionURL: "https://app.test/v"})
	if err != nil {
		t.Fatalf("Render override: %v", err)
	}
	if msg.Subject != "Project Verify" || !strings.Contains(msg.HTML, `href="https://app.test/v"`) {
		t.Fatalf("unexpected override message: %+v", msg)
	}
}
