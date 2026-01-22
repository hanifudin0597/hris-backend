package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Department represents a company department
type Department struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	Code        string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	ParentID    *int64         `gorm:"type:bigint" json:"parent_id,omitempty"`
	ManagerID   *int64         `gorm:"type:bigint" json:"manager_id,omitempty"`
	Description string         `gorm:"type:text" json:"description,omitempty"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Parent    *Department  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children  []Department `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Manager   *Employee    `gorm:"foreignKey:ManagerID" json:"manager,omitempty"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID" json:"employees,omitempty"`
	Positions []Position   `gorm:"foreignKey:DepartmentID" json:"positions,omitempty"`
}

// BeforeCreate generates UUID before creating
func (d *Department) BeforeCreate(tx *gorm.DB) error {
	if d.UUID == "" {
		d.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Department
func (Department) TableName() string {
	return "departments"
}
