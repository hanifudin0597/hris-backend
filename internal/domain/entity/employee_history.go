package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EmployeeHistory represents employee position/department change history
type EmployeeHistory struct {
	ID                   int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID                 string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID           int64     `gorm:"type:bigint;not null;index" json:"employee_id"`
	ChangeType           string    `gorm:"type:varchar(50);not null" json:"change_type"` // promotion, transfer, demotion, salary_change
	PreviousDepartmentID *int64    `gorm:"type:bigint" json:"previous_department_id,omitempty"`
	NewDepartmentID      *int64    `gorm:"type:bigint" json:"new_department_id,omitempty"`
	PreviousPositionID   *int64    `gorm:"type:bigint" json:"previous_position_id,omitempty"`
	NewPositionID        *int64    `gorm:"type:bigint" json:"new_position_id,omitempty"`
	EffectiveDate        string    `gorm:"type:date;not null" json:"effective_date"`
	Notes                string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedBy            *int64    `gorm:"type:bigint" json:"created_by,omitempty"`
	CreatedAt            time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	Employee           *Employee   `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	PreviousDepartment *Department `gorm:"foreignKey:PreviousDepartmentID" json:"previous_department,omitempty"`
	NewDepartment      *Department `gorm:"foreignKey:NewDepartmentID" json:"new_department,omitempty"`
	PreviousPosition   *Position   `gorm:"foreignKey:PreviousPositionID" json:"previous_position,omitempty"`
	NewPosition        *Position   `gorm:"foreignKey:NewPositionID" json:"new_position,omitempty"`
	Creator            *User       `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

// BeforeCreate generates UUID before creating
func (eh *EmployeeHistory) BeforeCreate(tx *gorm.DB) error {
	if eh.UUID == "" {
		eh.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for EmployeeHistory
func (EmployeeHistory) TableName() string {
	return "employee_history"
}

// Change type constants
const (
	ChangeTypePromotion    = "promotion"
	ChangeTypeTransfer     = "transfer"
	ChangeTypeDemotion     = "demotion"
	ChangeTypeSalaryChange = "salary_change"
)
