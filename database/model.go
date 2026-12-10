package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	CreatedAt time.Time       `gorm:"type:timestamp;not null" json:"created_at"`
	UpdatedAt *time.Time      `gorm:"type:timestamp;" json:"updated_at"`
	DeletedAt *gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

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
