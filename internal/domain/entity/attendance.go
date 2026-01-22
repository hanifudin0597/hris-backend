package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AttendanceLocation represents an allowed clock-in location
type AttendanceLocation struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string         `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	Name      string         `gorm:"type:varchar(255);not null" json:"name"`
	Address   string         `gorm:"type:text" json:"address,omitempty"`
	Latitude  float64        `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude float64        `gorm:"type:decimal(11,8);not null" json:"longitude"`
	Radius    int            `gorm:"not null" json:"radius"` // in meters
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate generates UUID before creating
func (al *AttendanceLocation) BeforeCreate(tx *gorm.DB) error {
	if al.UUID == "" {
		al.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for AttendanceLocation
func (AttendanceLocation) TableName() string {
	return "attendance_locations"
}

// Attendance represents an employee's daily attendance record
type Attendance struct {
	ID              int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID            string `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID      int64  `gorm:"type:bigint;not null;index" json:"employee_id"`
	AttendanceDate  string `gorm:"type:date;not null" json:"attendance_date"`
	ShiftScheduleID *int64 `gorm:"type:bigint" json:"shift_schedule_id,omitempty"`

	// Clock In
	ClockInTime       *time.Time `gorm:"type:timestamp" json:"clock_in_time,omitempty"`
	ClockInLatitude   *float64   `gorm:"type:decimal(10,8)" json:"clock_in_latitude,omitempty"`
	ClockInLongitude  *float64   `gorm:"type:decimal(11,8)" json:"clock_in_longitude,omitempty"`
	ClockInLocationID *int64     `gorm:"type:bigint" json:"clock_in_location_id,omitempty"`
	ClockInPhotoURL   string     `gorm:"type:text" json:"clock_in_photo_url,omitempty"`
	ClockInNotes      string     `gorm:"type:text" json:"clock_in_notes,omitempty"`

	// Clock Out
	ClockOutTime       *time.Time `gorm:"type:timestamp" json:"clock_out_time,omitempty"`
	ClockOutLatitude   *float64   `gorm:"type:decimal(10,8)" json:"clock_out_latitude,omitempty"`
	ClockOutLongitude  *float64   `gorm:"type:decimal(11,8)" json:"clock_out_longitude,omitempty"`
	ClockOutLocationID *int64     `gorm:"type:bigint" json:"clock_out_location_id,omitempty"`
	ClockOutPhotoURL   string     `gorm:"type:text" json:"clock_out_photo_url,omitempty"`
	ClockOutNotes      string     `gorm:"type:text" json:"clock_out_notes,omitempty"`

	// Status
	Status       string `gorm:"type:varchar(50);not null" json:"status"` // present, late, absent, leave, holiday
	IsLate       bool   `gorm:"default:false" json:"is_late"`
	LateDuration int    `gorm:"default:0" json:"late_duration"`          // in minutes
	WorkDuration *int   `gorm:"type:int" json:"work_duration,omitempty"` // in minutes

	// Validation
	IsManual      bool      `gorm:"default:false" json:"is_manual"`
	ApprovedBy    *int64    `gorm:"type:bigint" json:"approved_by,omitempty"`
	ApprovalNotes string    `gorm:"type:text" json:"approval_notes,omitempty"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Employee         *Employee           `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	ShiftSchedule    *ShiftSchedule      `gorm:"foreignKey:ShiftScheduleID" json:"shift_schedule,omitempty"`
	ClockInLocation  *AttendanceLocation `gorm:"foreignKey:ClockInLocationID" json:"clock_in_location,omitempty"`
	ClockOutLocation *AttendanceLocation `gorm:"foreignKey:ClockOutLocationID" json:"clock_out_location,omitempty"`
	Approver         *User               `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
}

// BeforeCreate generates UUID before creating
func (a *Attendance) BeforeCreate(tx *gorm.DB) error {
	if a.UUID == "" {
		a.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for Attendance
func (Attendance) TableName() string {
	return "attendances"
}

// TimesheetEntry represents a timesheet entry
type TimesheetEntry struct {
	ID              int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID            string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	EmployeeID      int64      `gorm:"type:bigint;not null;index" json:"employee_id"`
	AttendanceID    *int64     `gorm:"type:bigint" json:"attendance_id,omitempty"`
	EntryDate       string     `gorm:"type:date;not null" json:"entry_date"`
	StartTime       string     `gorm:"type:time;not null" json:"start_time"`
	EndTime         string     `gorm:"type:time;not null" json:"end_time"`
	Duration        int        `gorm:"not null" json:"duration"` // in minutes
	ProjectName     string     `gorm:"type:varchar(255)" json:"project_name,omitempty"`
	TaskDescription string     `gorm:"type:text" json:"task_description,omitempty"`
	Status          string     `gorm:"type:varchar(50);default:'draft'" json:"status"` // draft, submitted, approved, rejected
	ApprovedBy      *int64     `gorm:"type:bigint" json:"approved_by,omitempty"`
	ApprovalNotes   string     `gorm:"type:text" json:"approval_notes,omitempty"`
	ApprovedAt      *time.Time `gorm:"type:timestamp" json:"approved_at,omitempty"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	Employee   *Employee   `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	Attendance *Attendance `gorm:"foreignKey:AttendanceID" json:"attendance,omitempty"`
	Approver   *User       `gorm:"foreignKey:ApprovedBy" json:"approver,omitempty"`
}

// BeforeCreate generates UUID before creating
func (te *TimesheetEntry) BeforeCreate(tx *gorm.DB) error {
	if te.UUID == "" {
		te.UUID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for TimesheetEntry
func (TimesheetEntry) TableName() string {
	return "timesheet_entries"
}

// Attendance status constants
const (
	AttendanceStatusPresent = "present"
	AttendanceStatusLate    = "late"
	AttendanceStatusAbsent  = "absent"
	AttendanceStatusLeave   = "leave"
	AttendanceStatusHoliday = "holiday"
)

// Timesheet status constants
const (
	TimesheetStatusDraft     = "draft"
	TimesheetStatusSubmitted = "submitted"
	TimesheetStatusApproved  = "approved"
	TimesheetStatusRejected  = "rejected"
)
