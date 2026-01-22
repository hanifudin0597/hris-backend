package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OvertimePolicy represents overtime calculation rules
type OvertimePolicy struct {
	ID               int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID             string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name             string         `gorm:"type:varchar(100);not null" json:"name"`
	OvertimeType     string         `gorm:"type:varchar(50);not null" json:"overtime_type"`    // weekday, weekend, holiday
	RateMultiplier   float64        `gorm:"type:decimal(4,2);not null" json:"rate_multiplier"` // 1.5, 2.0, etc.
	MinDuration      int            `gorm:"default:60" json:"min_duration"`                    // min in minutes
	MaxDuration      int            `gorm:"default:240" json:"max_duration"`                   // max in minutes
	RoundingMinutes  int            `gorm:"default:30" json:"rounding_minutes"`                // round to nearest X minutes
	RequiresApproval bool           `gorm:"default:true" json:"requires_approval"`
	ApprovalLevels   int            `gorm:"default:1" json:"approval_levels"`
	IsActive         bool           `gorm:"default:true" json:"is_active"`
	CreatedAt        time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (op *OvertimePolicy) BeforeCreate(tx *gorm.DB) error {
	if op.UUID == "" {
		op.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for OvertimePolicy
func (OvertimePolicy) TableName() string {
	return "overtime_policies"
}

// OvertimeRequest represents an overtime work request
type OvertimeRequest struct {
	ID               int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID             string `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID       int64  `gorm:"type:bigint;not null;index" json:"employee_id"`
	OvertimeDate     string `gorm:"type:date;not null" json:"overtime_date"`
	StartTime        string `gorm:"type:time;not null" json:"start_time"`
	EndTime          string `gorm:"type:time;not null" json:"end_time"`
	Duration         int    `gorm:"not null" json:"duration"` // in minutes
	OvertimePolicyID *int64 `gorm:"type:bigint" json:"overtime_policy_id,omitempty"`
	OvertimeType     string `gorm:"type:varchar(50);not null" json:"overtime_type"` // weekday, weekend, holiday
	ProjectName      string `gorm:"type:varchar(255)" json:"project_name,omitempty"`
	TaskDescription  string `gorm:"type:text;not null" json:"task_description"`
	DocumentURL      string `gorm:"type:text" json:"document_url,omitempty"`

	// Calculation
	RateMultiplier  *float64 `gorm:"type:decimal(4,2)" json:"rate_multiplier,omitempty"`
	CalculatedHours *float64 `gorm:"type:decimal(5,2)" json:"calculated_hours,omitempty"`

	// Approval
	Status            string     `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, approved, rejected, cancelled
	CurrentApproverID *int64     `gorm:"type:bigint" json:"current_approver_id,omitempty"`
	ApprovedBy        *int64     `gorm:"type:bigint" json:"approved_by,omitempty"`
	RejectedBy        *int64     `gorm:"type:bigint" json:"rejected_by,omitempty"`
	ApprovalNotes     string     `gorm:"type:text" json:"approval_notes,omitempty"`
	ApprovedAt        *time.Time `gorm:"type:timestamp" json:"approved_at,omitempty"`
	RejectedAt        *time.Time `gorm:"type:timestamp" json:"rejected_at,omitempty"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Employee        *Employee              `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	OvertimePolicy  *OvertimePolicy        `gorm:"foreignKey:OvertimePolicyID" json:"overtime_policy,omitempty"`
	CurrentApprover *User                  `gorm:"foreignKey:CurrentApproverID" json:"current_approver,omitempty"`
	Approver        *User                  `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
	Rejector        *User                  `gorm:"foreignKey:RejectedBy" json:"rejector,omitempty"`
	ApprovalFlows   []OvertimeApprovalFlow `gorm:"foreignKey:OvertimeRequestID" json:"approval_flows,omitempty"`
}

// BeforeCreate generates UUID before creating
func (or *OvertimeRequest) BeforeCreate(tx *gorm.DB) error {
	if or.UUID == "" {
		or.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for OvertimeRequest
func (OvertimeRequest) TableName() string {
	return "overtime_requests"
}

// OvertimeApprovalFlow represents an approval step in the overtime workflow
type OvertimeApprovalFlow struct {
	ID                int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID              string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	OvertimeRequestID int64      `gorm:"type:bigint;not null;index" json:"overtime_request_id"`
	ApproverID        int64      `gorm:"type:bigint;not null" json:"approver_id"`
	ApproverLevel     int        `gorm:"not null" json:"approver_level"`
	Status            string     `gorm:"type:varchar(50);default:'pending'" json:"status"`
	Notes             string     `gorm:"type:text" json:"notes,omitempty"`
	ActionAt          *time.Time `gorm:"type:timestamp" json:"action_at,omitempty"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	OvertimeRequest *OvertimeRequest `gorm:"foreignKey:OvertimeRequestID" json:"overtime_request,omitempty"`
	Approver        *User            `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
}

// BeforeCreate generates UUID before creating
func (oaf *OvertimeApprovalFlow) BeforeCreate(tx *gorm.DB) error {
	if oaf.UUID == "" {
		oaf.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for OvertimeApprovalFlow
func (OvertimeApprovalFlow) TableName() string {
	return "overtime_approval_flows"
}

// Overtime type constants
const (
	OvertimeTypeWeekday = "weekday"
	OvertimeTypeWeekend = "weekend"
	OvertimeTypeHoliday = "holiday"
)

// Overtime request status constants
const (
	OvertimeStatusPending   = "pending"
	OvertimeStatusApproved  = "approved"
	OvertimeStatusRejected  = "rejected"
	OvertimeStatusCancelled = "cancelled"
)
