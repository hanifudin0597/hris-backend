package database

import (
	"hris-backend/internal/domain/entity"
	"hris-backend/pkg/logger"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AutoMigrate runs auto migration for all entities
func AutoMigrate(db *gorm.DB) error {
	logger.Info("Running database auto-migration...")

	err := db.AutoMigrate(
		// Core entities
		&entity.User{},
		&entity.Department{},
		&entity.Position{},
		&entity.Employee{},
		&entity.EmployeeDocument{},
		&entity.EmployeeHistory{},

		// Shift & Attendance
		&entity.ShiftType{},
		&entity.ShiftSchedule{},
		&entity.ShiftSwapRequest{},
		&entity.AttendanceLocation{},
		&entity.Attendance{},
		&entity.TimesheetEntry{},

		// Leave
		&entity.LeaveType{},
		&entity.LeaveQuota{},
		&entity.LeaveRequest{},
		&entity.LeaveApprovalFlow{},
		&entity.LeaveBlackoutDate{},

		// Overtime
		&entity.OvertimePolicy{},
		&entity.OvertimeRequest{},
		&entity.OvertimeApprovalFlow{},

		// System
		&entity.CompanySetting{},
		&entity.Holiday{},
		&entity.Announcement{},
		&entity.Notification{},
		&entity.ActivityLog{},
	)

	if err != nil {
		return err
	}

	logger.Info("Database migration completed successfully")
	return nil
}

// SeedDefaultData seeds initial data
func SeedDefaultData(db *gorm.DB) error {
	logger.Info("Seeding default data...")

	// Check if admin user exists
	var count int64
	db.Model(&entity.User{}).Where("role = ?", entity.RoleAdmin).Count(&count)
	if count == 0 {
		// Create default admin user with password: Admin123!
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("Admin123!"), 12)
		if err != nil {
			logger.Warn("Failed to hash admin password", "error", err)
		} else {
			adminUser := &entity.User{
				Email:        "admin@hris.com",
				PasswordHash: string(hashedPassword),
				Role:         entity.RoleAdmin,
				IsActive:     true,
			}
			if err := db.Create(adminUser).Error; err != nil {
				logger.Warn("Failed to create admin user", "error", err)
			} else {
				logger.Info("Default admin user created", "email", adminUser.Email)
			}
		}
	}

	// Seed default leave types if none exist
	db.Model(&entity.LeaveType{}).Count(&count)
	if count == 0 {
		leaveTypes := []entity.LeaveType{
			{Name: "Annual Leave", Code: "AL", Quota: 12, IsPaid: true, MinNoticeDays: 3, ColorCode: "#4CAF50"},
			{Name: "Sick Leave", Code: "SL", Quota: 12, IsPaid: true, RequiresDocument: true, ColorCode: "#F44336"},
			{Name: "Maternity Leave", Code: "ML", Quota: 90, IsPaid: true, ColorCode: "#E91E63"},
			{Name: "Paternity Leave", Code: "PL", Quota: 2, IsPaid: true, ColorCode: "#2196F3"},
			{Name: "Unpaid Leave", Code: "UL", Quota: 30, IsPaid: false, MinNoticeDays: 7, ColorCode: "#9E9E9E"},
		}
		for _, lt := range leaveTypes {
			if err := db.Create(&lt).Error; err != nil {
				logger.Warn("Failed to create leave type", "name", lt.Name, "error", err)
			}
		}
		logger.Info("Default leave types created")
	}

	// Seed default overtime policies if none exist
	db.Model(&entity.OvertimePolicy{}).Count(&count)
	if count == 0 {
		policies := []entity.OvertimePolicy{
			{Name: "Weekday Overtime", OvertimeType: entity.OvertimeTypeWeekday, RateMultiplier: 1.5, MinDuration: 60, MaxDuration: 240},
			{Name: "Weekend Overtime", OvertimeType: entity.OvertimeTypeWeekend, RateMultiplier: 2.0, MinDuration: 60, MaxDuration: 480},
			{Name: "Holiday Overtime", OvertimeType: entity.OvertimeTypeHoliday, RateMultiplier: 3.0, MinDuration: 60, MaxDuration: 480},
		}
		for _, p := range policies {
			if err := db.Create(&p).Error; err != nil {
				logger.Warn("Failed to create overtime policy", "name", p.Name, "error", err)
			}
		}
		logger.Info("Default overtime policies created")
	}

	// Seed default shift types if none exist
	db.Model(&entity.ShiftType{}).Count(&count)
	if count == 0 {
		shiftTypes := []entity.ShiftType{
			{Name: "Morning Shift", Code: "MS", StartTime: "08:00:00", EndTime: "17:00:00", BreakDuration: 60, GracePeriod: 15, ColorCode: "#FFC107"},
			{Name: "Afternoon Shift", Code: "AS", StartTime: "14:00:00", EndTime: "23:00:00", BreakDuration: 60, GracePeriod: 15, ColorCode: "#FF9800"},
			{Name: "Night Shift", Code: "NS", StartTime: "22:00:00", EndTime: "07:00:00", BreakDuration: 60, GracePeriod: 15, IsNightShift: true, ColorCode: "#673AB7"},
		}
		for _, st := range shiftTypes {
			if err := db.Create(&st).Error; err != nil {
				logger.Warn("Failed to create shift type", "name", st.Name, "error", err)
			}
		}
		logger.Info("Default shift types created")
	}

	logger.Info("Default data seeding completed")
	return nil
}
