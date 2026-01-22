package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EmployeeDocument represents an employee document
type EmployeeDocument struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID   int64     `gorm:"type:bigint;not null;index" json:"employee_id"`
	DocumentType string    `gorm:"type:varchar(100);not null" json:"document_type"` // ktp, npwp, contract, certificate
	DocumentName string    `gorm:"type:varchar(255);not null" json:"document_name"`
	FileURL      string    `gorm:"type:text;not null" json:"file_url"`
	FileSize     int64     `gorm:"type:bigint" json:"file_size,omitempty"`
	UploadedBy   *int64    `gorm:"type:bigint" json:"uploaded_by,omitempty"`
	UploadedAt   time.Time `gorm:"autoCreateTime" json:"uploaded_at"`
	ExpiryDate   *string   `gorm:"type:date" json:"expiry_date,omitempty"`
	Notes        string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Employee *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Uploader *User     `gorm:"foreignKey:UploadedBy" json:"uploader,omitempty"`
}

// BeforeCreate generates UUID before creating
func (ed *EmployeeDocument) BeforeCreate(tx *gorm.DB) error {
	if ed.UUID == "" {
		ed.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for EmployeeDocument
func (EmployeeDocument) TableName() string {
	return "employee_documents"
}

// Document type constants
const (
	DocTypeKTP         = "ktp"
	DocTypeNPWP        = "npwp"
	DocTypeContract    = "contract"
	DocTypeCertificate = "certificate"
	DocTypeOther       = "other"
)
