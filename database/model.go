package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IDModel provides a UUID primary key without CreatedAt, UpdatedAt, or DeletedAt.
type IDModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
}

// BeforeCreate ensures a UUID primary key is populated if unset.
func (m *IDModel) BeforeCreate(_ *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// TextIDModel provides a text primary key without CreatedAt, UpdatedAt, or DeletedAt.
type TextIDModel struct {
	ID string `gorm:"type:text;primaryKey" json:"id"`
}

// NewTextID constructs a TextIDModel with the given string ID.
func NewTextID(id string) TextIDModel {
	return TextIDModel{ID: id}
}

// CreatedModel provides a creation timestamp without UpdatedAt or DeletedAt.
type CreatedModel struct {
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

// NewCreated constructs a CreatedModel with the given timestamp.
func NewCreated(now time.Time) CreatedModel {
	return CreatedModel{CreatedAt: now}
}

// BeforeCreate populates CreatedAt when omitted.
func (m *CreatedModel) BeforeCreate(_ *gorm.DB) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return nil
}

// UpdatedModel provides an update timestamp without CreatedAt or DeletedAt.
type UpdatedModel struct {
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

// NewUpdated constructs an UpdatedModel with the given timestamp.
func NewUpdated(now time.Time) UpdatedModel {
	return UpdatedModel{UpdatedAt: now}
}

// BeforeUpdate populates UpdatedAt when omitted.
func (m *UpdatedModel) BeforeUpdate(_ *gorm.DB) error {
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = time.Now().UTC()
	}
	return nil
}

// TimestampModel provides non-null creation and update timestamps without soft-delete.
type TimestampModel struct {
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

// NewTimestamp constructs a TimestampModel with both timestamps initialised to now.
func NewTimestamp(now time.Time) TimestampModel {
	return TimestampModel{CreatedAt: now, UpdatedAt: now}
}

// BeforeCreate populates CreatedAt and UpdatedAt when omitted.
func (m *TimestampModel) BeforeCreate(_ *gorm.DB) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = m.CreatedAt
	}
	return nil
}

// BeforeUpdate populates UpdatedAt when omitted.
func (m *TimestampModel) BeforeUpdate(_ *gorm.DB) error {
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = time.Now().UTC()
	}
	return nil
}

// OptionalTimestampModel provides CreatedAt and a nullable UpdatedAt (nil until updated).
type OptionalTimestampModel struct {
	CreatedAt time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamptz" json:"updated_at"`
}

// NewOptionalTimestamp constructs an OptionalTimestampModel with CreatedAt set and UpdatedAt nil.
func NewOptionalTimestamp(now time.Time) OptionalTimestampModel {
	return OptionalTimestampModel{CreatedAt: now}
}

// BeforeCreate populates CreatedAt when omitted.
func (m *OptionalTimestampModel) BeforeCreate(_ *gorm.DB) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return nil
}

// BeforeUpdate populates UpdatedAt when nil or zero.
func (m *OptionalTimestampModel) BeforeUpdate(_ *gorm.DB) error {
	if m.UpdatedAt == nil || m.UpdatedAt.IsZero() {
		now := time.Now().UTC()
		m.UpdatedAt = &now
	}
	return nil
}

// SoftDeleteModel provides GORM soft-delete support.
type SoftDeleteModel struct {
	DeletedAt gorm.DeletedAt `gorm:"type:timestamptz;index" json:"deleted_at"`
}

// TextBaseModel provides a text primary key with CreatedAt and UpdatedAt timestamps (no soft-delete).
type TextBaseModel struct {
	TextIDModel
	TimestampModel
}

// NewTextBase constructs a TextBaseModel with the given ID and timestamp.
func NewTextBase(id string, now time.Time) TextBaseModel {
	return TextBaseModel{
		TextIDModel:    NewTextID(id),
		TimestampModel: NewTimestamp(now),
	}
}

// TextSoftDeleteBaseModel provides TextBaseModel plus GORM soft-delete support.
type TextSoftDeleteBaseModel struct {
	TextBaseModel
	SoftDeleteModel
}

// BaseModel provides a UUID primary key, timestamps, and soft-delete support.
type BaseModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	CreatedAt time.Time       `gorm:"type:timestamp;not null" json:"created_at"`
	UpdatedAt *time.Time      `gorm:"type:timestamp;" json:"updated_at"`
	DeletedAt *gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// AuditModel provides optional CreatedBy and UpdatedBy UUID audit columns.
type AuditModel struct {
	CreatedBy *uuid.UUID `gorm:"type:uuid;index" json:"created_by"`
	UpdatedBy *uuid.UUID `gorm:"type:uuid;index" json:"updated_by"`
}

func (m *BaseModel) Init(tx *gorm.DB, target any) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}

	now := time.Now()
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}

	if userID, ok := tx.Get("user_id"); ok {
		if auditable, ok := target.(interface {
			setAudit(*uuid.UUID)
		}); ok {
			if id, ok := userID.(uuid.UUID); ok {
				auditable.setAudit(&id)
			}
		}
	}
}

func (m *AuditModel) SetAudit(tx *gorm.DB) {
	if userID, ok := tx.Get("user_id"); ok {
		if id, ok := userID.(uuid.UUID); ok {
			m.CreatedBy = &id
			m.UpdatedBy = &id
		}
	}
}

func (m *BaseModel) BeforeUpdate(_ *gorm.DB) error {
	if m.UpdatedAt == nil || m.UpdatedAt.IsZero() {
		now := time.Now()
		m.UpdatedAt = &now
	}
	return nil
}
