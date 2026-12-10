package dictionary

import (
	"testing"
	"testing/fstest"
)

func TestBuiltInAndRegisterFSOverride(t *testing.T) {
	if got := T(LocaleEN, "general.success", nil); got != "Operation completed successfully." {
		t.Fatalf("unexpected core en message: %q", got)
	}
	if got := T(LocaleID, "general.data.empty", Params{"var": "User"}); got != "Data User tidak ditemukan." {
		t.Fatalf("unexpected core id interpolation: %q", got)
	}
	if got := T(Locale("fr"), "general.success", nil); got != "Operation completed successfully." {
		t.Fatalf("expected fallback to DefaultLocale, got %q", got)
	}

	orig := T(LocaleEN, "user.profile.found", nil)
	t.Cleanup(func() {
		Register(LocaleEN, map[string]string{"user.profile.found": orig})
	})

	fsys := fstest.MapFS{
		"locales/en_US.json": {Data: []byte(`{"user.profile.found":"Project profile loaded.","order.created":"Order {{id}} created."}`)},
		"locales/id_ID.json": {Data: []byte(`{"order.created":"Pesanan {{id}} dibuat."}`)},
	}
	if err := RegisterFS(fsys, map[Locale]string{
		LocaleEN: "locales/en_US.json",
		LocaleID: "locales/id_ID.json",
	}); err != nil {
		t.Fatalf("RegisterFS: %v", err)
	}

	if got := T(LocaleEN, "user.profile.found", nil); got != "Project profile loaded." {
		t.Fatalf("expected project override, got %q", got)
	}
	if got := T(LocaleID, "order.created", Params{"id": 42}); got != "Pesanan 42 dibuat." {
		t.Fatalf("expected project key interpolation, got %q", got)
	}
	// Core keys not overridden must remain intact.
	if got := T(LocaleID, "general.success", nil); got != "Proses berhasil dilakukan." {
		t.Fatalf("core key should remain intact, got %q", got)
	}
}
