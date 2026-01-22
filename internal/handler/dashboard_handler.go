package handler

import (
	"context"
	"time"

	"hris-backend/internal/domain/repository"
	"hris-backend/internal/middleware"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// GetHRDashboard returns the HR dashboard handler
func GetHRDashboard(
	employeeRepo repository.EmployeeRepository,
	attendanceRepo repository.AttendanceRepository,
	leaveRepo repository.LeaveRepository,
	overtimeRepo repository.OvertimeRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		totalEmployees, _ := employeeRepo.CountActive(ctx)
		todayPresent, _ := attendanceRepo.CountTodayPresent(ctx)
		todayLate, _ := attendanceRepo.CountTodayLate(ctx)
		pendingLeaves, _ := leaveRepo.CountPendingRequests(ctx)
		pendingOvertimes, _ := overtimeRepo.CountPendingRequests(ctx)

		dashboard := gin.H{
			"total_employees":   totalEmployees,
			"today_present":     todayPresent,
			"today_late":        todayLate,
			"today_absent":      totalEmployees - todayPresent,
			"pending_leaves":    pendingLeaves,
			"pending_overtimes": pendingOvertimes,
			"attendance_rate":   calculateRate(todayPresent, totalEmployees),
		}

		utils.SuccessResponse(c, "HR Dashboard retrieved successfully", dashboard)
	}
}

// GetManagerDashboard returns the manager dashboard handler
func GetManagerDashboard(
	employeeRepo repository.EmployeeRepository,
	attendanceRepo repository.AttendanceRepository,
	leaveRepo repository.LeaveRepository,
	overtimeRepo repository.OvertimeRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		userID := middleware.GetUserID(c)

		// Get team members count (in production, filter by manager)
		_ = userID // TODO: filter by manager

		todayPresent, _ := attendanceRepo.CountTodayPresent(ctx)
		todayLate, _ := attendanceRepo.CountTodayLate(ctx)
		pendingLeaves, _ := leaveRepo.CountPendingByApprover(ctx, userID)
		pendingOvertimes, _ := overtimeRepo.CountPendingByApprover(ctx, userID)

		dashboard := gin.H{
			"today_present":     todayPresent,
			"today_late":        todayLate,
			"pending_approvals": pendingLeaves + pendingOvertimes,
			"pending_leaves":    pendingLeaves,
			"pending_overtimes": pendingOvertimes,
		}

		utils.SuccessResponse(c, "Manager Dashboard retrieved successfully", dashboard)
	}
}

// GetEmployeeDashboard returns the employee dashboard handler
func GetEmployeeDashboard(
	employeeRepo repository.EmployeeRepository,
	attendanceRepo repository.AttendanceRepository,
	leaveRepo repository.LeaveRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		userID := middleware.GetUserID(c)

		// Get employee's data
		employee, _ := employeeRepo.FindByUserID(ctx, userID)

		var employeeID int64
		if employee != nil {
			employeeID = employee.ID
		}

		// Get today's attendance
		todayAttendance, _ := getTodayAttendance(ctx, attendanceRepo, employeeID)

		// Get leave balance
		leaveQuotas, _ := leaveRepo.FindQuotasByEmployee(ctx, employeeID, time.Now().Year())

		dashboard := gin.H{
			"employee":         employee,
			"today_attendance": todayAttendance,
			"leave_balance":    leaveQuotas,
		}

		utils.SuccessResponse(c, "Employee Dashboard retrieved successfully", dashboard)
	}
}

func calculateRate(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

func getTodayAttendance(ctx context.Context, repo repository.AttendanceRepository, employeeID int64) (interface{}, error) {
	today := time.Now().Format("2006-01-02")
	return repo.FindByEmployeeAndDate(ctx, employeeID, today)
}
