package httpx_test

import (
	"testing"

	"github.com/YIDTech/yuyuid-core/httpx"
)

type sample struct {
	Realm string `json:"realm" validate:"required,min=2"`
	Email string `json:"email" validate:"omitempty,email"`
}

func TestValidate_OK(t *testing.T) {
	if fields := httpx.Validate(&sample{Realm: "master"}); fields != nil {
		t.Fatalf("expected no errors, got %v", fields)
	}
}

func TestValidate_UsesJSONKeysAndMessages(t *testing.T) {
	fields := httpx.Validate(&sample{Realm: "", Email: "nope"})
	if fields == nil {
		t.Fatal("expected validation errors")
	}
	if got := fields["realm"]; got != "is required" {
		t.Errorf("realm: want %q, got %q", "is required", got)
	}
	if got := fields["email"]; got != "must be a valid email address" {
		t.Errorf("email: want valid-email message, got %q", got)
	}
}
