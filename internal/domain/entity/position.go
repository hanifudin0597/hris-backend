package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Position represents a job position
type Position struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Code         string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Level        string         `gorm:"type:varchar(50)" json:"level,omitempty"` // staff, supervisor, manager, director
	DepartmentID *int64         `gorm:"type:bigint" json:"department_id,omitempty"`
	Description  string         `gorm:"type:text" json:"description,omitempty"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Department *Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Employees  []Employee  `gorm:"foreignKey:PositionID" json:"employees,omitempty"`
}

// BeforeCreate generates UUID before creating
func (p *Position) BeforeCreate(tx *gorm.DB) error {
	if p.UUID == "" {
		p.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Position
func (Position) TableName() string {
	return "positions"
}

// Position level constants
const (
	LevelStaff      = "staff"
	LevelSupervisor = "supervisor"
	LevelManager    = "manager"
	LevelDirector   = "director"
)

// IsValidLevel checks if the level is valid
func IsValidLevel(level string) bool {
	switch level {
	case LevelStaff, LevelSupervisor, LevelManager, LevelDirector, "":
		return true
	default:
		return false
	}
}
