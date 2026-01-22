package mysql

import (
	"context"
	"time"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type attendanceRepository struct {
	db *gorm.DB
}

// NewAttendanceRepository creates a new attendance repository
func NewAttendanceRepository(db *gorm.DB) repository.AttendanceRepository {
	return &attendanceRepository{db: db}
}

func (r *attendanceRepository) Create(ctx context.Context, att *entity.Attendance) error {
	return r.db.WithContext(ctx).Create(att).Error
}

func (r *attendanceRepository) FindByID(ctx context.Context, id int64) (*entity.Attendance, error) {
	var att entity.Attendance
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("ShiftSchedule").
		Preload("ClockInLocation").
		Preload("ClockOutLocation").
		First(&att, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *attendanceRepository) FindByUUID(ctx context.Context, uuid string) (*entity.Attendance, error) {
	var att entity.Attendance
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("ShiftSchedule").
		Preload("ClockInLocation").
		Preload("ClockOutLocation").
		First(&att, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *attendanceRepository) FindByEmployeeAndDate(ctx context.Context, employeeID int64, date string) (*entity.Attendance, error) {
	var att entity.Attendance
	err := r.db.WithContext(ctx).
		Preload("ShiftSchedule").
		First(&att, "employee_id = ? AND attendance_date = ?", employeeID, date).Error
	if err != nil {
		return nil, err
	}
	return &att, nil
}

func (r *attendanceRepository) FindAll(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.Attendance, int64, error) {
	var attendances []entity.Attendance
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Attendance{})

	if employeeID > 0 {
		query = query.Where("employee_id = ?", employeeID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if startDate != "" {
		query = query.Where("attendance_date >= ?", startDate)
	}

	if endDate != "" {
		query = query.Where("attendance_date <= ?", endDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("ShiftSchedule.ShiftType").
		Offset(offset).
		Limit(limit).
		Order("attendance_date DESC").
		Find(&attendances).Error

	return attendances, total, err
}

func (r *attendanceRepository) Update(ctx context.Context, att *entity.Attendance) error {
	return r.db.WithContext(ctx).Save(att).Error
}

// Locations

func (r *attendanceRepository) CreateLocation(ctx context.Context, loc *entity.AttendanceLocation) error {
	return r.db.WithContext(ctx).Create(loc).Error
}

func (r *attendanceRepository) FindLocationByID(ctx context.Context, id int64) (*entity.AttendanceLocation, error) {
	var loc entity.AttendanceLocation
	err := r.db.WithContext(ctx).First(&loc, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &loc, nil
}

func (r *attendanceRepository) FindLocationByUUID(ctx context.Context, uuid string) (*entity.AttendanceLocation, error) {
	var loc entity.AttendanceLocation
	err := r.db.WithContext(ctx).First(&loc, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &loc, nil
}

func (r *attendanceRepository) FindAllLocations(ctx context.Context) ([]entity.AttendanceLocation, error) {
	var locations []entity.AttendanceLocation
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&locations).Error
	return locations, err
}

// Timesheet

func (r *attendanceRepository) CreateTimesheetEntry(ctx context.Context, entry *entity.TimesheetEntry) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *attendanceRepository) FindTimesheetByEmployeeAndDate(ctx context.Context, employeeID int64, date string) ([]entity.TimesheetEntry, error) {
	var entries []entity.TimesheetEntry
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND entry_date = ?", employeeID, date).
		Find(&entries).Error
	return entries, err
}

// Stats

func (r *attendanceRepository) CountByStatusAndDateRange(ctx context.Context, status, startDate, endDate string) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&entity.Attendance{}).Where("status = ?", status)

	if startDate != "" {
		query = query.Where("attendance_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("attendance_date <= ?", endDate)
	}

	err := query.Count(&count).Error
	return count, err
}

func (r *attendanceRepository) CountTodayPresent(ctx context.Context) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.WithContext(ctx).Model(&entity.Attendance{}).
		Where("attendance_date = ? AND status IN ?", today, []string{entity.AttendanceStatusPresent, entity.AttendanceStatusLate}).
		Count(&count).Error
	return count, err
}

func (r *attendanceRepository) CountTodayLate(ctx context.Context) (int64, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := r.db.WithContext(ctx).Model(&entity.Attendance{}).
		Where("attendance_date = ? AND is_late = ?", today, true).
		Count(&count).Error
	return count, err
}

func (r *attendanceRepository) CountTodayAbsent(ctx context.Context, totalEmployees int64) (int64, error) {
	present, err := r.CountTodayPresent(ctx)
	if err != nil {
		return 0, err
	}
	return totalEmployees - present, nil
}
