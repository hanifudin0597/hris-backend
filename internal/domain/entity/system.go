package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CompanySetting represents a company configuration setting
type CompanySetting struct {
	ID          int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Key         string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"key"`
	Value       string         `gorm:"type:text" json:"value"`
	DataType    string         `gorm:"type:varchar(50)" json:"data_type"` // string, integer, boolean, json
	Category    string         `gorm:"type:varchar(100)" json:"category"` // general, attendance, leave, overtime
	Description string         `gorm:"type:text" json:"description,omitempty"`
	IsEditable  bool           `gorm:"default:true" json:"is_editable"`
	UpdatedBy   *int64         `gorm:"type:bigint" json:"updated_by,omitempty"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Updater *User `gorm:"foreignKey:UpdatedBy" json:"updater,omitempty"`
}

// BeforeCreate generates UUID before creating
func (cs *CompanySetting) BeforeCreate(tx *gorm.DB) error {
	if cs.UUID == "" {
		cs.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for CompanySetting
func (CompanySetting) TableName() string {
	return "company_settings"
}

// Holiday represents a company/national holiday
type Holiday struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Date        string    `gorm:"type:date;not null" json:"date"`
	IsNational  bool      `gorm:"default:true" json:"is_national"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// BeforeCreate generates UUID before creating
func (h *Holiday) BeforeCreate(tx *gorm.DB) error {
	if h.UUID == "" {
		h.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Holiday
func (Holiday) TableName() string {
	return "holidays"
}

// Announcement represents a company announcement
type Announcement struct {
	ID                 int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID               string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Title              string         `gorm:"type:varchar(255);not null" json:"title"`
	Content            string         `gorm:"type:text;not null" json:"content"`
	Priority           string         `gorm:"type:varchar(50);default:'normal'" json:"priority"`     // low, normal, high, urgent
	TargetAudience     string         `gorm:"type:varchar(50);default:'all'" json:"target_audience"` // all, department, position
	TargetDepartmentID *int64         `gorm:"type:bigint" json:"target_department_id,omitempty"`
	TargetPositionID   *int64         `gorm:"type:bigint" json:"target_position_id,omitempty"`
	PublishDate        *time.Time     `gorm:"type:timestamp" json:"publish_date,omitempty"`
	ExpireDate         *time.Time     `gorm:"type:timestamp" json:"expire_date,omitempty"`
	IsPublished        bool           `gorm:"default:false" json:"is_published"`
	CreatedBy          *int64         `gorm:"type:bigint" json:"created_by,omitempty"`
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	TargetDepartment *Department `gorm:"foreignKey:TargetDepartmentID" json:"target_department,omitempty"`
	TargetPosition   *Position   `gorm:"foreignKey:TargetPositionID" json:"target_position,omitempty"`
	Creator          *User       `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

// BeforeCreate generates UUID before creating
func (a *Announcement) BeforeCreate(tx *gorm.DB) error {
	if a.UUID == "" {
		a.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Announcement
func (Announcement) TableName() string {
	return "announcements"
}

// Notification represents a user notification
type Notification struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID          string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	UserID        int64      `gorm:"type:bigint;not null;index" json:"user_id"`
	Title         string     `gorm:"type:varchar(255);not null" json:"title"`
	Message       string     `gorm:"type:text;not null" json:"message"`
	Type          string     `gorm:"type:varchar(50);not null" json:"type"`            // leave, overtime, shift, announcement, system
	ReferenceType string     `gorm:"type:varchar(50)" json:"reference_type,omitempty"` // leave_request, overtime_request, etc.
	ReferenceID   *int64     `gorm:"type:bigint" json:"reference_id,omitempty"`
	IsRead        bool       `gorm:"default:false" json:"is_read"`
	ReadAt        *time.Time `gorm:"type:timestamp" json:"read_at,omitempty"`
	ActionURL     string     `gorm:"type:text" json:"action_url,omitempty"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate generates UUID before creating
func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.UUID == "" {
		n.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Notification
func (Notification) TableName() string {
	return "notifications"
}

// ActivityLog represents an activity audit log
type ActivityLog struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string    `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	UserID      *int64    `gorm:"type:bigint;index" json:"user_id,omitempty"`
	Action      string    `gorm:"type:varchar(100);not null" json:"action"`      // create, update, delete, approve, reject
	EntityType  string    `gorm:"type:varchar(100);not null" json:"entity_type"` // employee, leave_request, attendance
	EntityID    *int64    `gorm:"type:bigint" json:"entity_id,omitempty"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	IPAddress   string    `gorm:"type:varchar(45)" json:"ip_address,omitempty"`
	UserAgent   string    `gorm:"type:text" json:"user_agent,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// BeforeCreate generates UUID before creating
func (al *ActivityLog) BeforeCreate(tx *gorm.DB) error {
	if al.UUID == "" {
		al.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for ActivityLog
func (ActivityLog) TableName() string {
	return "activity_logs"
}

// Notification type constants
const (
	NotificationTypeLeave        = "leave"
	NotificationTypeOvertime     = "overtime"
	NotificationTypeShift        = "shift"
	NotificationTypeAnnouncement = "announcement"
	NotificationTypeSystem       = "system"
)

// Activity action constants
const (
	ActionCreate  = "create"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionApprove = "approve"
	ActionReject  = "reject"
)

// Announcement priority constants
const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// Setting category constants
const (
	CategoryGeneral    = "general"
	CategoryAttendance = "attendance"
	CategoryLeave      = "leave"
	CategoryOvertime   = "overtime"
)
