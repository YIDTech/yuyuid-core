package database

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/schema"
)

func parseFields(t *testing.T, model any) map[string]*schema.Field {
	t.Helper()
	s, err := schema.Parse(model, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("schema.Parse(%T): %v", model, err)
	}
	fields := make(map[string]*schema.Field, len(s.Fields))
	for _, f := range s.Fields {
		if f.DBName != "" {
			fields[f.DBName] = f
		}
	}
	return fields
}

func TestIDModelsOmitTimestamps(t *testing.T) {
	type uuidOnly struct {
		IDModel
		Name string `gorm:"type:text"`
	}
	type textOnly struct {
		TextIDModel
		Name string `gorm:"type:text"`
	}

	for _, tc := range []struct {
		name     string
		model    any
		wantType schema.DataType
	}{
		{"uuid", &uuidOnly{}, schema.String},
		{"text", &textOnly{}, schema.String},
	} {
		fields := parseFields(t, tc.model)
		if _, ok := fields["id"]; !ok {
			t.Fatalf("%s: missing id column", tc.name)
		}
		if !fields["id"].PrimaryKey {
			t.Fatalf("%s: id should be primary key", tc.name)
		}
		if _, hasCreated := fields["created_at"]; hasCreated {
			t.Fatalf("%s: unexpected created_at column", tc.name)
		}
		if _, hasUpdated := fields["updated_at"]; hasUpdated {
			t.Fatalf("%s: unexpected updated_at column", tc.name)
		}
		if _, hasDeleted := fields["deleted_at"]; hasDeleted {
			t.Fatalf("%s: unexpected deleted_at column", tc.name)
		}
	}
}

func TestComposableTextModels(t *testing.T) {
	type appendOnly struct {
		TextIDModel
		CreatedModel
	}
	type softDeleteUser struct {
		TextSoftDeleteBaseModel
	}
	type rsvpEntity struct {
		TextIDModel
		OptionalTimestampModel
	}

	appendFields := parseFields(t, &appendOnly{})
	if _, ok := appendFields["created_at"]; !ok {
		t.Fatal("appendOnly: missing created_at")
	}
	if _, ok := appendFields["updated_at"]; ok {
		t.Fatal("appendOnly: unexpected updated_at")
	}

	userFields := parseFields(t, &softDeleteUser{})
	for _, col := range []string{"id", "created_at", "updated_at", "deleted_at"} {
		if _, ok := userFields[col]; !ok {
			t.Fatalf("softDeleteUser: missing %s", col)
		}
	}

	rsvpFields := parseFields(t, &rsvpEntity{})
	if rsvpFields["updated_at"].NotNull {
		t.Fatal("rsvpEntity: updated_at should be nullable")
	}
}

func TestModelHooks(t *testing.T) {
	var idm IDModel
	if err := idm.BeforeCreate(nil); err != nil {
		t.Fatalf("IDModel.BeforeCreate: %v", err)
	}
	if idm.ID == uuid.Nil {
		t.Fatal("IDModel.BeforeCreate should populate UUID")
	}

	var tm TimestampModel
	if err := tm.BeforeCreate(nil); err != nil {
		t.Fatalf("TimestampModel.BeforeCreate: %v", err)
	}
	if tm.CreatedAt.IsZero() || tm.UpdatedAt.IsZero() {
		t.Fatal("TimestampModel.BeforeCreate should populate CreatedAt and UpdatedAt")
	}

	fixed := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	tb := NewTextBase("inv_123", fixed)
	if tb.ID != "inv_123" || !tb.CreatedAt.Equal(fixed) || !tb.UpdatedAt.Equal(fixed) {
		t.Fatalf("NewTextBase mismatch: %+v", tb)
	}

	opt := NewOptionalTimestamp(fixed)
	if !opt.CreatedAt.Equal(fixed) || opt.UpdatedAt != nil {
		t.Fatalf("NewOptionalTimestamp mismatch: %+v", opt)
	}
	if err := opt.BeforeUpdate(nil); err != nil {
		t.Fatalf("OptionalTimestampModel.BeforeUpdate: %v", err)
	}
	if opt.UpdatedAt == nil || opt.UpdatedAt.IsZero() {
		t.Fatal("OptionalTimestampModel.BeforeUpdate should populate UpdatedAt")
	}
}
