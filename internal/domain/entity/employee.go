package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Employee represents an employee
type Employee struct {
	ID             int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID           string  `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`
	UserID         *int64  `gorm:"type:bigint;uniqueIndex" json:"user_id,omitempty"`
	EmployeeNumber string  `gorm:"type:varchar(50);uniqueIndex;not null" json:"employee_number"`
	FirstName      string  `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName       string  `gorm:"type:varchar(100);not null" json:"last_name"`
	FullName       string  `gorm:"type:varchar(255);not null" json:"full_name"`
	Email          string  `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Phone          string  `gorm:"type:varchar(20)" json:"phone,omitempty"`
	DateOfBirth    *string `gorm:"type:date" json:"date_of_birth,omitempty"`
	Gender         string  `gorm:"type:varchar(10)" json:"gender,omitempty"` // male, female, other
	MaritalStatus  string  `gorm:"type:varchar(20)" json:"marital_status,omitempty"`
	Address        string  `gorm:"type:text" json:"address,omitempty"`
	City           string  `gorm:"type:varchar(100)" json:"city,omitempty"`
	Province       string  `gorm:"type:varchar(100)" json:"province,omitempty"`
	PostalCode     string  `gorm:"type:varchar(10)" json:"postal_code,omitempty"`
	Country        string  `gorm:"type:varchar(100);default:'Indonesia'" json:"country"`

	// Employment Info
	DepartmentID     *int64  `gorm:"type:bigint" json:"department_id,omitempty"`
	PositionID       *int64  `gorm:"type:bigint" json:"position_id,omitempty"`
	ManagerID        *int64  `gorm:"type:bigint" json:"manager_id,omitempty"`
	EmploymentType   string  `gorm:"type:varchar(50)" json:"employment_type,omitempty"`   // permanent, contract, internship
	EmploymentStatus string  `gorm:"type:varchar(50)" json:"employment_status,omitempty"` // active, resigned, terminated
	JoinDate         string  `gorm:"type:date;not null" json:"join_date"`
	EndDate          *string `gorm:"type:date" json:"end_date,omitempty"`
	ProbationEndDate *string `gorm:"type:date" json:"probation_end_date,omitempty"`

	// Bank Info
	BankName          string `gorm:"type:varchar(100)" json:"bank_name,omitempty"`
	BankAccountNumber string `gorm:"type:varchar(50)" json:"bank_account_number,omitempty"`
	BankAccountHolder string `gorm:"type:varchar(255)" json:"bank_account_holder,omitempty"`

	// Emergency Contact
	EmergencyContactName     string `gorm:"type:varchar(255)" json:"emergency_contact_name,omitempty"`
	EmergencyContactPhone    string `gorm:"type:varchar(20)" json:"emergency_contact_phone,omitempty"`
	EmergencyContactRelation string `gorm:"type:varchar(50)" json:"emergency_contact_relation,omitempty"`

	ProfilePhotoURL string         `gorm:"type:text" json:"profile_photo_url,omitempty"`
	IsActive        bool           `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User       *User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Department *Department        `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Position   *Position          `gorm:"foreignKey:PositionID" json:"position,omitempty"`
	Manager    *Employee          `gorm:"foreignKey:ManagerID" json:"manager,omitempty"`
	Documents  []EmployeeDocument `gorm:"foreignKey:EmployeeID" json:"documents,omitempty"`
	History    []EmployeeHistory  `gorm:"foreignKey:EmployeeID" json:"history,omitempty"`
}

// BeforeCreate generates UUID before creating
func (e *Employee) BeforeCreate(tx *gorm.DB) error {
	if e.UUID == "" {
		e.UUID = uuid.New().String()
	}
	// Generate full name
	e.FullName = e.FirstName + " " + e.LastName
	return nil
}

// BeforeUpdate updates full name before update
func (e *Employee) BeforeUpdate(tx *gorm.DB) error {
	e.FullName = e.FirstName + " " + e.LastName
	return nil
}

// TableName returns the table name for Employee
func (Employee) TableName() string {
	return "employees"
}

// Employment type constants
const (
	EmploymentTypePermanent  = "permanent"
	EmploymentTypeContract   = "contract"
	EmploymentTypeInternship = "internship"
)

// Employment status constants
const (
	EmploymentStatusActive     = "active"
	EmploymentStatusResigned   = "resigned"
	EmploymentStatusTerminated = "terminated"
)

// Gender constants
const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)
