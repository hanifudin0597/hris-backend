package repository

import (
	"context"
	"time"

	"hris-backend/internal/domain/entity"
)

// AttendanceRepository defines the interface for attendance data access
type AttendanceRepository interface {
	Create(ctx context.Context, att *entity.Attendance) error
	FindByID(ctx context.Context, id int64) (*entity.Attendance, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.Attendance, error)
	FindByEmployeeAndDate(ctx context.Context, employeeID int64, date string) (*entity.Attendance, error)
	FindAll(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.Attendance, int64, error)
	Update(ctx context.Context, att *entity.Attendance) error

	// Locations
	CreateLocation(ctx context.Context, loc *entity.AttendanceLocation) error
	FindLocationByID(ctx context.Context, id int64) (*entity.AttendanceLocation, error)
	FindLocationByUUID(ctx context.Context, uuid string) (*entity.AttendanceLocation, error)
	FindAllLocations(ctx context.Context) ([]entity.AttendanceLocation, error)

	// Timesheet
	CreateTimesheetEntry(ctx context.Context, entry *entity.TimesheetEntry) error
	FindTimesheetByEmployeeAndDate(ctx context.Context, employeeID int64, date string) ([]entity.TimesheetEntry, error)

	// Stats
	CountByStatusAndDateRange(ctx context.Context, status, startDate, endDate string) (int64, error)
	CountTodayPresent(ctx context.Context) (int64, error)
	CountTodayLate(ctx context.Context) (int64, error)
	CountTodayAbsent(ctx context.Context, totalEmployees int64) (int64, error)
}

// ShiftRepository defines the interface for shift data access
type ShiftRepository interface {
	// Shift Types
	CreateType(ctx context.Context, st *entity.ShiftType) error
	FindTypeByID(ctx context.Context, id int64) (*entity.ShiftType, error)
	FindTypeByUUID(ctx context.Context, uuid string) (*entity.ShiftType, error)
	FindTypeByCode(ctx context.Context, code string) (*entity.ShiftType, error)
	FindAllTypes(ctx context.Context) ([]entity.ShiftType, error)
	UpdateType(ctx context.Context, st *entity.ShiftType) error
	DeleteType(ctx context.Context, id int64) error

	// Shift Schedules
	CreateSchedule(ctx context.Context, ss *entity.ShiftSchedule) error
	CreateScheduleBulk(ctx context.Context, schedules []entity.ShiftSchedule) error
	FindScheduleByID(ctx context.Context, id int64) (*entity.ShiftSchedule, error)
	FindScheduleByUUID(ctx context.Context, uuid string) (*entity.ShiftSchedule, error)
	FindScheduleByEmployeeAndDate(ctx context.Context, employeeID int64, date string) (*entity.ShiftSchedule, error)
	FindSchedules(ctx context.Context, page, limit int, employeeID int64, startDate, endDate, status string) ([]entity.ShiftSchedule, int64, error)
	UpdateSchedule(ctx context.Context, ss *entity.ShiftSchedule) error
	PublishSchedules(ctx context.Context, ids []int64) error

	// Swap Requests
	CreateSwapRequest(ctx context.Context, req *entity.ShiftSwapRequest) error
	FindSwapRequestByID(ctx context.Context, id int64) (*entity.ShiftSwapRequest, error)
	FindSwapRequestByUUID(ctx context.Context, uuid string) (*entity.ShiftSwapRequest, error)
	FindSwapRequests(ctx context.Context, page, limit int, employeeID int64, status string) ([]entity.ShiftSwapRequest, int64, error)
	UpdateSwapRequest(ctx context.Context, req *entity.ShiftSwapRequest) error
}

// LeaveRepository defines the interface for leave data access
type LeaveRepository interface {
	// Leave Types
	CreateType(ctx context.Context, lt *entity.LeaveType) error
	FindTypeByID(ctx context.Context, id int64) (*entity.LeaveType, error)
	FindTypeByUUID(ctx context.Context, uuid string) (*entity.LeaveType, error)
	FindTypeByCode(ctx context.Context, code string) (*entity.LeaveType, error)
	FindAllTypes(ctx context.Context) ([]entity.LeaveType, error)
	UpdateType(ctx context.Context, lt *entity.LeaveType) error

	// Leave Quotas
	CreateQuota(ctx context.Context, lq *entity.LeaveQuota) error
	FindQuotaByID(ctx context.Context, id int64) (*entity.LeaveQuota, error)
	FindQuotaByUUID(ctx context.Context, uuid string) (*entity.LeaveQuota, error)
	FindQuotasByEmployee(ctx context.Context, employeeID int64, year int) ([]entity.LeaveQuota, error)
	FindQuotaByEmployeeAndType(ctx context.Context, employeeID, leaveTypeID int64, year int) (*entity.LeaveQuota, error)
	UpdateQuota(ctx context.Context, lq *entity.LeaveQuota) error

	// Leave Requests
	CreateRequest(ctx context.Context, lr *entity.LeaveRequest) error
	FindRequestByID(ctx context.Context, id int64) (*entity.LeaveRequest, error)
	FindRequestByUUID(ctx context.Context, uuid string) (*entity.LeaveRequest, error)
	FindRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.LeaveRequest, int64, error)
	FindPendingByApprover(ctx context.Context, approverID int64, page, limit int) ([]entity.LeaveRequest, int64, error)
	UpdateRequest(ctx context.Context, lr *entity.LeaveRequest) error

	// Approval Flow
	CreateApprovalFlow(ctx context.Context, flow *entity.LeaveApprovalFlow) error
	FindApprovalFlowsByRequest(ctx context.Context, requestID int64) ([]entity.LeaveApprovalFlow, error)
	UpdateApprovalFlow(ctx context.Context, flow *entity.LeaveApprovalFlow) error

	// Blackout Dates
	FindBlackoutDate(ctx context.Context, date string) (*entity.LeaveBlackoutDate, error)
	FindBlackoutDates(ctx context.Context, startDate, endDate string) ([]entity.LeaveBlackoutDate, error)
	CreateBlackoutDate(ctx context.Context, bd *entity.LeaveBlackoutDate) error

	// Calendar
	FindApprovedLeavesByDateRange(ctx context.Context, startDate, endDate string, departmentID int64) ([]entity.LeaveRequest, error)

	// Stats
	CountPendingRequests(ctx context.Context) (int64, error)
	CountPendingByApprover(ctx context.Context, approverID int64) (int64, error)
}

// OvertimeRepository defines the interface for overtime data access
type OvertimeRepository interface {
	// Policies
	CreatePolicy(ctx context.Context, op *entity.OvertimePolicy) error
	FindPolicyByID(ctx context.Context, id int64) (*entity.OvertimePolicy, error)
	FindPolicyByUUID(ctx context.Context, uuid string) (*entity.OvertimePolicy, error)
	FindPolicyByType(ctx context.Context, overtimeType string) (*entity.OvertimePolicy, error)
	FindAllPolicies(ctx context.Context) ([]entity.OvertimePolicy, error)
	UpdatePolicy(ctx context.Context, op *entity.OvertimePolicy) error

	// Requests
	CreateRequest(ctx context.Context, or *entity.OvertimeRequest) error
	FindRequestByID(ctx context.Context, id int64) (*entity.OvertimeRequest, error)
	FindRequestByUUID(ctx context.Context, uuid string) (*entity.OvertimeRequest, error)
	FindRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.OvertimeRequest, int64, error)
	FindPendingByApprover(ctx context.Context, approverID int64, page, limit int) ([]entity.OvertimeRequest, int64, error)
	UpdateRequest(ctx context.Context, or *entity.OvertimeRequest) error
	BulkUpdateStatus(ctx context.Context, ids []int64, status string, approverID int64, approvedAt time.Time) error

	// Approval Flow
	CreateApprovalFlow(ctx context.Context, flow *entity.OvertimeApprovalFlow) error
	FindApprovalFlowsByRequest(ctx context.Context, requestID int64) ([]entity.OvertimeApprovalFlow, error)
	UpdateApprovalFlow(ctx context.Context, flow *entity.OvertimeApprovalFlow) error

	// Reports
	GetOvertimeSummary(ctx context.Context, startDate, endDate string, departmentID int64) ([]OvertimeSummary, error)

	// Stats
	CountPendingRequests(ctx context.Context) (int64, error)
	CountPendingByApprover(ctx context.Context, approverID int64) (int64, error)
}

// OvertimeSummary represents aggregated overtime data for reports
type OvertimeSummary struct {
	EmployeeID   int64   `json:"employee_id"`
	EmployeeName string  `json:"employee_name"`
	TotalHours   float64 `json:"total_hours"`
	TotalDays    int     `json:"total_days"`
}

// NotificationRepository defines the interface for notification data access
type NotificationRepository interface {
	Create(ctx context.Context, notif *entity.Notification) error
	FindByID(ctx context.Context, id int64) (*entity.Notification, error)
	FindByUUID(ctx context.Context, uuid string) (*entity.Notification, error)
	FindByUser(ctx context.Context, userID int64, page, limit int, unreadOnly bool) ([]entity.Notification, int64, error)
	MarkAsRead(ctx context.Context, id int64) error
	MarkAllAsRead(ctx context.Context, userID int64) error
	Delete(ctx context.Context, id int64) error
	CountUnread(ctx context.Context, userID int64) (int64, error)
}

// ActivityLogRepository defines the interface for activity log data access
type ActivityLogRepository interface {
	Create(ctx context.Context, log *entity.ActivityLog) error
	FindByEntity(ctx context.Context, entityType string, entityID int64, page, limit int) ([]entity.ActivityLog, int64, error)
	FindByUser(ctx context.Context, userID int64, page, limit int) ([]entity.ActivityLog, int64, error)
}
