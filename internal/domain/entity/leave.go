package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LeaveType represents a type of leave
type LeaveType struct {
	ID                 int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID               string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name               string         `gorm:"type:varchar(100);not null" json:"name"`
	Code               string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Quota              int            `gorm:"not null" json:"quota"` // annual quota in days
	IsPaid             bool           `gorm:"default:true" json:"is_paid"`
	RequiresDocument   bool           `gorm:"default:false" json:"requires_document"`
	MaxConsecutiveDays *int           `gorm:"type:int" json:"max_consecutive_days,omitempty"`
	MinNoticeDays      int            `gorm:"default:0" json:"min_notice_days"`
	Description        string         `gorm:"type:text" json:"description,omitempty"`
	ColorCode          string         `gorm:"type:varchar(7)" json:"color_code,omitempty"`
	IsActive           bool           `gorm:"default:true" json:"is_active"`
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (lt *LeaveType) BeforeCreate(tx *gorm.DB) error {
	if lt.UUID == "" {
		lt.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for LeaveType
func (LeaveType) TableName() string {
	return "leave_types"
}

// LeaveQuota represents an employee's leave quota for a year
type LeaveQuota struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID           string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID     int64     `gorm:"type:bigint;not null;index" json:"employee_id"`
	LeaveTypeID    int64     `gorm:"type:bigint;not null" json:"leave_type_id"`
	Year           int       `gorm:"not null" json:"year"`
	TotalQuota     int       `gorm:"not null" json:"total_quota"`
	UsedQuota      int       `gorm:"default:0" json:"used_quota"`
	RemainingQuota int       `gorm:"not null" json:"remaining_quota"`
	CarriedForward int       `gorm:"default:0" json:"carried_forward"`
	ExpiredDate    *string   `gorm:"type:date" json:"expired_date,omitempty"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Employee  *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	LeaveType *LeaveType `gorm:"foreignKey:LeaveTypeID" json:"leave_type,omitempty"`
}

// BeforeCreate generates UUID before creating
func (lq *LeaveQuota) BeforeCreate(tx *gorm.DB) error {
	if lq.UUID == "" {
		lq.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for LeaveQuota
func (LeaveQuota) TableName() string {
	return "leave_quotas"
}

// LeaveRequest represents a leave request
type LeaveRequest struct {
	ID               int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID             string `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID       int64  `gorm:"type:bigint;not null;index" json:"employee_id"`
	LeaveTypeID      int64  `gorm:"type:bigint;not null" json:"leave_type_id"`
	LeaveQuotaID     *int64 `gorm:"type:bigint" json:"leave_quota_id,omitempty"`
	StartDate        string `gorm:"type:date;not null" json:"start_date"`
	EndDate          string `gorm:"type:date;not null" json:"end_date"`
	TotalDays        int    `gorm:"not null" json:"total_days"`
	Reason           string `gorm:"type:text;not null" json:"reason"`
	DocumentURL      string `gorm:"type:text" json:"document_url,omitempty"`
	EmergencyContact string `gorm:"type:varchar(255)" json:"emergency_contact,omitempty"`
	EmergencyPhone   string `gorm:"type:varchar(20)" json:"emergency_phone,omitempty"`

	// Approval Workflow
	Status            string     `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, approved, rejected, cancelled
	CurrentApproverID *int64     `gorm:"type:bigint" json:"current_approver_id,omitempty"`
	ApprovedBy        *int64     `gorm:"type:bigint" json:"approved_by,omitempty"`
	RejectedBy        *int64     `gorm:"type:bigint" json:"rejected_by,omitempty"`
	ApprovalNotes     string     `gorm:"type:text" json:"approval_notes,omitempty"`
	ApprovedAt        *time.Time `gorm:"type:timestamp" json:"approved_at,omitempty"`
	RejectedAt        *time.Time `gorm:"type:timestamp" json:"rejected_at,omitempty"`
	CancelledAt       *time.Time `gorm:"type:timestamp" json:"cancelled_at,omitempty"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Employee        *Employee           `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	LeaveType       *LeaveType          `gorm:"foreignKey:LeaveTypeID" json:"leave_type,omitempty"`
	LeaveQuota      *LeaveQuota         `gorm:"foreignKey:LeaveQuotaID" json:"leave_quota,omitempty"`
	CurrentApprover *User               `gorm:"foreignKey:CurrentApproverID" json:"current_approver,omitempty"`
	Approver        *User               `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
	Rejector        *User               `gorm:"foreignKey:RejectedBy" json:"rejector,omitempty"`
	ApprovalFlows   []LeaveApprovalFlow `gorm:"foreignKey:LeaveRequestID" json:"approval_flows,omitempty"`
}

// BeforeCreate generates UUID before creating
func (lr *LeaveRequest) BeforeCreate(tx *gorm.DB) error {
	if lr.UUID == "" {
		lr.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for LeaveRequest
func (LeaveRequest) TableName() string {
	return "leave_requests"
}

// LeaveApprovalFlow represents an approval step in the leave workflow
type LeaveApprovalFlow struct {
	ID             int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID           string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	LeaveRequestID int64      `gorm:"type:bigint;not null;index" json:"leave_request_id"`
	ApproverID     int64      `gorm:"type:bigint;not null" json:"approver_id"`
	ApproverLevel  int        `gorm:"not null" json:"approver_level"`                   // 1, 2, 3 (sequential)
	Status         string     `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, approved, rejected, skipped
	Notes          string     `gorm:"type:text" json:"notes,omitempty"`
	ActionAt       *time.Time `gorm:"type:timestamp" json:"action_at,omitempty"`
	CreatedAt      time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	LeaveRequest *LeaveRequest `gorm:"foreignKey:LeaveRequestID" json:"leave_request,omitempty"`
	Approver     *User         `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
}

// BeforeCreate generates UUID before creating
func (laf *LeaveApprovalFlow) BeforeCreate(tx *gorm.DB) error {
	if laf.UUID == "" {
		laf.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for LeaveApprovalFlow
func (LeaveApprovalFlow) TableName() string {
	return "leave_approval_flows"
}

// LeaveBlackoutDate represents dates when leave cannot be taken
type LeaveBlackoutDate struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Date      string    `gorm:"type:date;not null;uniqueIndex" json:"date"`
	Reason    string    `gorm:"type:varchar(255);not null" json:"reason"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// BeforeCreate generates UUID before creating
func (lbd *LeaveBlackoutDate) BeforeCreate(tx *gorm.DB) error {
	if lbd.UUID == "" {
		lbd.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for LeaveBlackoutDate
func (LeaveBlackoutDate) TableName() string {
	return "leave_blackout_dates"
}

// Leave request status constants
const (
	LeaveStatusPending   = "pending"
	LeaveStatusApproved  = "approved"
	LeaveStatusRejected  = "rejected"
	LeaveStatusCancelled = "cancelled"
)

// Leave approval flow status constants
const (
	ApprovalFlowPending  = "pending"
	ApprovalFlowApproved = "approved"
	ApprovalFlowRejected = "rejected"
	ApprovalFlowSkipped  = "skipped"
)
