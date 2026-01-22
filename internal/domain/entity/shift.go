package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ShiftType represents a work shift definition
type ShiftType struct {
	ID             int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID           string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name           string         `gorm:"type:varchar(100);not null" json:"name"`
	Code           string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	StartTime      string         `gorm:"type:time;not null" json:"start_time"`
	EndTime        string         `gorm:"type:time;not null" json:"end_time"`
	BreakDuration  int            `gorm:"default:0" json:"break_duration"` // in minutes
	GracePeriod    int            `gorm:"default:0" json:"grace_period"`   // late tolerance in minutes
	ShiftAllowance float64        `gorm:"type:decimal(15,2);default:0" json:"shift_allowance"`
	IsNightShift   bool           `gorm:"default:false" json:"is_night_shift"`
	ColorCode      string         `gorm:"type:varchar(7)" json:"color_code,omitempty"` // hex color
	Description    string         `gorm:"type:text" json:"description,omitempty"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (st *ShiftType) BeforeCreate(tx *gorm.DB) error {
	if st.UUID == "" {
		st.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for ShiftType
func (ShiftType) TableName() string {
	return "shift_types"
}

// ShiftSchedule represents an employee's scheduled shift
type ShiftSchedule struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID   int64          `gorm:"type:bigint;not null;index" json:"employee_id"`
	ShiftTypeID  *int64         `gorm:"type:bigint" json:"shift_type_id,omitempty"`
	ScheduleDate string         `gorm:"type:date;not null" json:"schedule_date"`
	StartTime    string         `gorm:"type:time;not null" json:"start_time"`
	EndTime      string         `gorm:"type:time;not null" json:"end_time"`
	Location     string         `gorm:"type:varchar(255)" json:"location,omitempty"`
	Notes        string         `gorm:"type:text" json:"notes,omitempty"`
	Status       string         `gorm:"type:varchar(50);default:'scheduled'" json:"status"` // scheduled, published, completed, cancelled
	CreatedBy    *int64         `gorm:"type:bigint" json:"created_by,omitempty"`
	PublishedAt  *time.Time     `gorm:"type:timestamp" json:"published_at,omitempty"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Employee  *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	ShiftType *ShiftType `gorm:"foreignKey:ShiftTypeID" json:"shift_type,omitempty"`
	Creator   *User      `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

// BeforeCreate generates UUID before creating
func (ss *ShiftSchedule) BeforeCreate(tx *gorm.DB) error {
	if ss.UUID == "" {
		ss.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for ShiftSchedule
func (ShiftSchedule) TableName() string {
	return "shift_schedules"
}

// ShiftSwapRequest represents a shift swap request between employees
type ShiftSwapRequest struct {
	ID                  int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID                string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	RequesterID         int64      `gorm:"type:bigint;not null;index" json:"requester_id"`
	RequesterScheduleID int64      `gorm:"type:bigint;not null" json:"requester_schedule_id"`
	TargetEmployeeID    int64      `gorm:"type:bigint;not null" json:"target_employee_id"`
	TargetScheduleID    int64      `gorm:"type:bigint;not null" json:"target_schedule_id"`
	Reason              string     `gorm:"type:text" json:"reason,omitempty"`
	Status              string     `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, approved, rejected, cancelled
	ApprovedBy          *int64     `gorm:"type:bigint" json:"approved_by,omitempty"`
	ApprovalNotes       string     `gorm:"type:text" json:"approval_notes,omitempty"`
	ApprovedAt          *time.Time `gorm:"type:timestamp" json:"approved_at,omitempty"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Requester         *Employee      `gorm:"foreignKey:RequesterID" json:"requester,omitempty"`
	RequesterSchedule *ShiftSchedule `gorm:"foreignKey:RequesterScheduleID" json:"requester_schedule,omitempty"`
	TargetEmployee    *Employee      `gorm:"foreignKey:TargetEmployeeID" json:"target_employee,omitempty"`
	TargetSchedule    *ShiftSchedule `gorm:"foreignKey:TargetScheduleID" json:"target_schedule,omitempty"`
	Approver          *User          `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
}

// BeforeCreate generates UUID before creating
func (ssr *ShiftSwapRequest) BeforeCreate(tx *gorm.DB) error {
	if ssr.UUID == "" {
		ssr.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for ShiftSwapRequest
func (ShiftSwapRequest) TableName() string {
	return "shift_swap_requests"
}

// Shift schedule status constants
const (
	ShiftStatusScheduled = "scheduled"
	ShiftStatusPublished = "published"
	ShiftStatusCompleted = "completed"
	ShiftStatusCancelled = "cancelled"
)

// Swap request status constants
const (
	SwapStatusPending   = "pending"
	SwapStatusApproved  = "approved"
	SwapStatusRejected  = "rejected"
	SwapStatusCancelled = "cancelled"
)
