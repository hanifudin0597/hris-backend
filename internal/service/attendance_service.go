package service

import (
	"context"
	"errors"
	"math"
	"time"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// AttendanceService handles attendance business logic
type AttendanceService struct {
	attendanceRepo repository.AttendanceRepository
	employeeRepo   repository.EmployeeRepository
	shiftRepo      repository.ShiftRepository
}

// NewAttendanceService creates a new attendance service
func NewAttendanceService(
	attendanceRepo repository.AttendanceRepository,
	employeeRepo repository.EmployeeRepository,
	shiftRepo repository.ShiftRepository,
) *AttendanceService {
	return &AttendanceService{
		attendanceRepo: attendanceRepo,
		employeeRepo:   employeeRepo,
		shiftRepo:      shiftRepo,
	}
}

// ClockInInput represents clock in request data
type ClockInInput struct {
	EmployeeID int64 // internal ID
	Latitude   float64
	Longitude  float64
	PhotoURL   string
	Notes      string
}

// ClockIn records employee clock in
func (s *AttendanceService) ClockIn(ctx context.Context, input *ClockInInput) (*entity.Attendance, error) {
	today := time.Now().Format("2006-01-02")

	// Check if already clocked in today
	existing, err := s.attendanceRepo.FindByEmployeeAndDate(ctx, input.EmployeeID, today)
	if err == nil && existing.ClockInTime != nil {
		return nil, apperrors.Conflict("Already clocked in today")
	}

	// Get shift schedule for today
	var shiftScheduleID *int64
	var shiftStartTime *time.Time
	schedule, err := s.shiftRepo.FindScheduleByEmployeeAndDate(ctx, input.EmployeeID, today)
	if err == nil && schedule.ShiftType != nil {
		shiftScheduleID = &schedule.ID
		// Parse shift start time
		startTime, _ := time.Parse("15:04:05", schedule.ShiftType.StartTime)
		now := time.Now()
		shiftStart := time.Date(now.Year(), now.Month(), now.Day(), startTime.Hour(), startTime.Minute(), 0, 0, now.Location())
		shiftStartTime = &shiftStart
	}

	// Validate location against allowed locations
	locations, _ := s.attendanceRepo.FindAllLocations(ctx)
	var clockInLocationID *int64
	for _, loc := range locations {
		distance := calculateDistance(input.Latitude, input.Longitude, loc.Latitude, loc.Longitude)
		if distance <= float64(loc.Radius) {
			clockInLocationID = &loc.ID
			break
		}
	}

	now := time.Now()
	isLate := false
	lateDuration := 0

	// Check if late
	if shiftStartTime != nil {
		if now.After(*shiftStartTime) {
			isLate = true
			lateDuration = int(now.Sub(*shiftStartTime).Minutes())
			// Apply grace period if exists
			if schedule.ShiftType != nil && lateDuration <= schedule.ShiftType.GracePeriod {
				isLate = false
				lateDuration = 0
			}
		}
	}

	status := entity.AttendanceStatusPresent
	if isLate {
		status = entity.AttendanceStatusLate
	}

	attendance := &entity.Attendance{
		EmployeeID:        input.EmployeeID,
		AttendanceDate:    today,
		ShiftScheduleID:   shiftScheduleID,
		ClockInTime:       &now,
		ClockInLatitude:   &input.Latitude,
		ClockInLongitude:  &input.Longitude,
		ClockInLocationID: clockInLocationID,
		ClockInPhotoURL:   input.PhotoURL,
		ClockInNotes:      input.Notes,
		Status:            status,
		IsLate:            isLate,
		LateDuration:      lateDuration,
	}

	if existing != nil && existing.ID != 0 {
		attendance.ID = existing.ID
		attendance.UUID = existing.UUID
		if err := s.attendanceRepo.Update(ctx, attendance); err != nil {
			return nil, apperrors.InternalServer(err)
		}
	} else {
		if err := s.attendanceRepo.Create(ctx, attendance); err != nil {
			return nil, apperrors.InternalServer(err)
		}
	}

	return attendance, nil
}

// ClockOutInput represents clock out request data
type ClockOutInput struct {
	EmployeeID int64
	Latitude   float64
	Longitude  float64
	PhotoURL   string
	Notes      string
}

// ClockOut records employee clock out
func (s *AttendanceService) ClockOut(ctx context.Context, input *ClockOutInput) (*entity.Attendance, error) {
	today := time.Now().Format("2006-01-02")

	attendance, err := s.attendanceRepo.FindByEmployeeAndDate(ctx, input.EmployeeID, today)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.BadRequest("No clock in record found for today")
		}
		return nil, apperrors.InternalServer(err)
	}

	if attendance.ClockOutTime != nil {
		return nil, apperrors.Conflict("Already clocked out today")
	}

	// Validate location
	locations, _ := s.attendanceRepo.FindAllLocations(ctx)
	var clockOutLocationID *int64
	for _, loc := range locations {
		distance := calculateDistance(input.Latitude, input.Longitude, loc.Latitude, loc.Longitude)
		if distance <= float64(loc.Radius) {
			clockOutLocationID = &loc.ID
			break
		}
	}

	now := time.Now()
	attendance.ClockOutTime = &now
	attendance.ClockOutLatitude = &input.Latitude
	attendance.ClockOutLongitude = &input.Longitude
	attendance.ClockOutLocationID = clockOutLocationID
	attendance.ClockOutPhotoURL = input.PhotoURL
	attendance.ClockOutNotes = input.Notes

	// Calculate work duration
	if attendance.ClockInTime != nil {
		duration := int(now.Sub(*attendance.ClockInTime).Minutes())
		attendance.WorkDuration = &duration
	}

	if err := s.attendanceRepo.Update(ctx, attendance); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return attendance, nil
}

// GetByID retrieves an attendance by internal ID
func (s *AttendanceService) GetByID(ctx context.Context, id int64) (*entity.Attendance, error) {
	att, err := s.attendanceRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Attendance")
		}
		return nil, apperrors.InternalServer(err)
	}
	return att, nil
}

// GetByUUID retrieves an attendance by UUID
func (s *AttendanceService) GetByUUID(ctx context.Context, uuid string) (*entity.Attendance, error) {
	att, err := s.attendanceRepo.FindByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Attendance")
		}
		return nil, apperrors.InternalServer(err)
	}
	return att, nil
}

// GetAll retrieves all attendances with pagination
func (s *AttendanceService) GetAll(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.Attendance, int64, error) {
	return s.attendanceRepo.FindAll(ctx, page, limit, employeeID, status, startDate, endDate)
}

// ManualEntryInput represents manual attendance entry data
type ManualAttendanceInput struct {
	EmployeeID int64
	Date       string
	ClockIn    string
	ClockOut   string
	Status     string
	Notes      string
	ApprovedBy int64
}

// ManualEntry creates a manual attendance entry
func (s *AttendanceService) ManualEntry(ctx context.Context, input *ManualAttendanceInput) (*entity.Attendance, error) {
	// Parse times
	clockInTime, err := time.Parse("2006-01-02 15:04:05", input.Date+" "+input.ClockIn)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid clock in time format")
	}

	var clockOutTime *time.Time
	var workDuration *int
	if input.ClockOut != "" {
		parsed, err := time.Parse("2006-01-02 15:04:05", input.Date+" "+input.ClockOut)
		if err != nil {
			return nil, apperrors.BadRequest("Invalid clock out time format")
		}
		clockOutTime = &parsed
		duration := int(parsed.Sub(clockInTime).Minutes())
		workDuration = &duration
	}

	attendance := &entity.Attendance{
		EmployeeID:     input.EmployeeID,
		AttendanceDate: input.Date,
		ClockInTime:    &clockInTime,
		ClockOutTime:   clockOutTime,
		Status:         input.Status,
		WorkDuration:   workDuration,
		IsManual:       true,
		ApprovedBy:     &input.ApprovedBy,
		ApprovalNotes:  input.Notes,
	}

	if err := s.attendanceRepo.Create(ctx, attendance); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return attendance, nil
}

// GetSummary returns attendance summary
func (s *AttendanceService) GetSummary(ctx context.Context, startDate, endDate string) (map[string]int64, error) {
	present, _ := s.attendanceRepo.CountByStatusAndDateRange(ctx, entity.AttendanceStatusPresent, startDate, endDate)
	late, _ := s.attendanceRepo.CountByStatusAndDateRange(ctx, entity.AttendanceStatusLate, startDate, endDate)
	absent, _ := s.attendanceRepo.CountByStatusAndDateRange(ctx, entity.AttendanceStatusAbsent, startDate, endDate)
	leave, _ := s.attendanceRepo.CountByStatusAndDateRange(ctx, entity.AttendanceStatusLeave, startDate, endDate)

	return map[string]int64{
		"present": present,
		"late":    late,
		"absent":  absent,
		"leave":   leave,
	}, nil
}

// GetTodayStats returns today's attendance statistics
func (s *AttendanceService) GetTodayStats(ctx context.Context) (map[string]int64, error) {
	totalEmployees, _ := s.employeeRepo.CountActive(ctx)
	present, _ := s.attendanceRepo.CountTodayPresent(ctx)
	late, _ := s.attendanceRepo.CountTodayLate(ctx)
	absent := totalEmployees - present

	return map[string]int64{
		"total":   totalEmployees,
		"present": present,
		"late":    late,
		"absent":  absent,
	}, nil
}

// calculateDistance calculates distance between two coordinates in meters using Haversine formula
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // meters

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}
