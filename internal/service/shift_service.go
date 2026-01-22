package service

import (
	"context"
	"errors"
	"time"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
	apperrors "hris-backend/pkg/errors"

	"gorm.io/gorm"
)

// ShiftService handles shift business logic
type ShiftService struct {
	shiftRepo        repository.ShiftRepository
	employeeRepo     repository.EmployeeRepository
	notificationRepo repository.NotificationRepository
}

// NewShiftService creates a new shift service
func NewShiftService(
	shiftRepo repository.ShiftRepository,
	employeeRepo repository.EmployeeRepository,
	notificationRepo repository.NotificationRepository,
) *ShiftService {
	return &ShiftService{
		shiftRepo:        shiftRepo,
		employeeRepo:     employeeRepo,
		notificationRepo: notificationRepo,
	}
}

// Shift Types

func (s *ShiftService) GetAllTypes(ctx context.Context) ([]entity.ShiftType, error) {
	return s.shiftRepo.FindAllTypes(ctx)
}

func (s *ShiftService) CreateType(ctx context.Context, st *entity.ShiftType) error {
	_, err := s.shiftRepo.FindTypeByCode(ctx, st.Code)
	if err == nil {
		return apperrors.Conflict("Shift type code already exists")
	}
	return s.shiftRepo.CreateType(ctx, st)
}

func (s *ShiftService) UpdateType(ctx context.Context, uuid string, st *entity.ShiftType) error {
	existing, err := s.shiftRepo.FindTypeByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Shift type")
	}
	st.ID = existing.ID
	st.UUID = existing.UUID
	return s.shiftRepo.UpdateType(ctx, st)
}

func (s *ShiftService) DeleteType(ctx context.Context, uuid string) error {
	existing, err := s.shiftRepo.FindTypeByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Shift type")
	}
	return s.shiftRepo.DeleteType(ctx, existing.ID)
}

// Shift Schedules

type CreateScheduleInput struct {
	EmployeeID    int64
	ShiftTypeUUID string
	Date          string
	Location      string
	Notes         string
	CreatedBy     int64
}

func (s *ShiftService) CreateSchedule(ctx context.Context, input *CreateScheduleInput) (*entity.ShiftSchedule, error) {
	// Check for conflicts
	existing, err := s.shiftRepo.FindScheduleByEmployeeAndDate(ctx, input.EmployeeID, input.Date)
	if err == nil && existing != nil {
		return nil, apperrors.Conflict("Employee already has a schedule for this date")
	}

	// Get shift type for times
	shiftType, err := s.shiftRepo.FindTypeByUUID(ctx, input.ShiftTypeUUID)
	if err != nil {
		return nil, apperrors.NotFound("Shift type")
	}

	schedule := &entity.ShiftSchedule{
		EmployeeID:   input.EmployeeID,
		ShiftTypeID:  &shiftType.ID,
		ScheduleDate: input.Date,
		StartTime:    shiftType.StartTime,
		EndTime:      shiftType.EndTime,
		Location:     input.Location,
		Notes:        input.Notes,
		Status:       entity.ShiftStatusScheduled,
		CreatedBy:    &input.CreatedBy,
	}

	if err := s.shiftRepo.CreateSchedule(ctx, schedule); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	return schedule, nil
}

type CreateBulkScheduleInput struct {
	EmployeeIDs   []int64
	ShiftTypeUUID string
	StartDate     string
	EndDate       string
	Location      string
	CreatedBy     int64
}

func (s *ShiftService) CreateBulkSchedule(ctx context.Context, input *CreateBulkScheduleInput) error {
	shiftType, err := s.shiftRepo.FindTypeByUUID(ctx, input.ShiftTypeUUID)
	if err != nil {
		return apperrors.NotFound("Shift type")
	}

	startDate, _ := time.Parse("2006-01-02", input.StartDate)
	endDate, _ := time.Parse("2006-01-02", input.EndDate)

	var schedules []entity.ShiftSchedule
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		for _, empID := range input.EmployeeIDs {
			schedule := entity.ShiftSchedule{
				EmployeeID:   empID,
				ShiftTypeID:  &shiftType.ID,
				ScheduleDate: dateStr,
				StartTime:    shiftType.StartTime,
				EndTime:      shiftType.EndTime,
				Location:     input.Location,
				Status:       entity.ShiftStatusScheduled,
				CreatedBy:    &input.CreatedBy,
			}
			schedules = append(schedules, schedule)
		}
	}

	return s.shiftRepo.CreateScheduleBulk(ctx, schedules)
}

func (s *ShiftService) GetSchedules(ctx context.Context, page, limit int, employeeID int64, startDate, endDate, status string) ([]entity.ShiftSchedule, int64, error) {
	return s.shiftRepo.FindSchedules(ctx, page, limit, employeeID, startDate, endDate, status)
}

func (s *ShiftService) UpdateSchedule(ctx context.Context, uuid string, ss *entity.ShiftSchedule) error {
	existing, err := s.shiftRepo.FindScheduleByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Shift schedule")
	}
	ss.ID = existing.ID
	ss.UUID = existing.UUID
	return s.shiftRepo.UpdateSchedule(ctx, ss)
}

func (s *ShiftService) PublishSchedules(ctx context.Context, ids []int64) error {
	err := s.shiftRepo.PublishSchedules(ctx, ids)
	if err != nil {
		return apperrors.InternalServer(err)
	}

	// Send notifications
	for _, id := range ids {
		schedule, _ := s.shiftRepo.FindScheduleByID(ctx, id)
		if schedule != nil {
			emp, _ := s.employeeRepo.FindByID(ctx, schedule.EmployeeID)
			if emp != nil && emp.UserID != nil {
				_ = s.notificationRepo.Create(ctx, &entity.Notification{
					UserID:        *emp.UserID,
					Title:         "Shift Schedule Published",
					Message:       "Your shift schedule for " + schedule.ScheduleDate + " has been published",
					Type:          entity.NotificationTypeShift,
					ReferenceType: "shift_schedule",
					ReferenceID:   &schedule.ID,
				})
			}
		}
	}

	return nil
}

func (s *ShiftService) GetCalendar(ctx context.Context, startDate, endDate string, employeeID int64) ([]entity.ShiftSchedule, error) {
	schedules, _, err := s.shiftRepo.FindSchedules(ctx, 1, 1000, employeeID, startDate, endDate, "")
	return schedules, err
}

// Swap Requests

type CreateSwapRequestInput struct {
	RequesterID           int64
	RequesterScheduleUUID string
	TargetEmployeeID      int64
	TargetScheduleUUID    string
	Reason                string
}

func (s *ShiftService) CreateSwapRequest(ctx context.Context, input *CreateSwapRequestInput) (*entity.ShiftSwapRequest, error) {
	// Verify schedules exist and get their IDs
	requesterSchedule, err := s.shiftRepo.FindScheduleByUUID(ctx, input.RequesterScheduleUUID)
	if err != nil {
		return nil, apperrors.NotFound("Requester schedule")
	}

	targetSchedule, err := s.shiftRepo.FindScheduleByUUID(ctx, input.TargetScheduleUUID)
	if err != nil {
		return nil, apperrors.NotFound("Target schedule")
	}

	request := &entity.ShiftSwapRequest{
		RequesterID:         input.RequesterID,
		RequesterScheduleID: requesterSchedule.ID,
		TargetEmployeeID:    input.TargetEmployeeID,
		TargetScheduleID:    targetSchedule.ID,
		Reason:              input.Reason,
		Status:              entity.SwapStatusPending,
	}

	if err := s.shiftRepo.CreateSwapRequest(ctx, request); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	// Notify target employee
	targetEmp, _ := s.employeeRepo.FindByID(ctx, input.TargetEmployeeID)
	if targetEmp != nil && targetEmp.UserID != nil {
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *targetEmp.UserID,
			Title:         "Shift Swap Request",
			Message:       "You have received a shift swap request",
			Type:          entity.NotificationTypeShift,
			ReferenceType: "shift_swap_request",
			ReferenceID:   &request.ID,
		})
	}

	return request, nil
}

func (s *ShiftService) GetSwapRequests(ctx context.Context, page, limit int, employeeID int64, status string) ([]entity.ShiftSwapRequest, int64, error) {
	return s.shiftRepo.FindSwapRequests(ctx, page, limit, employeeID, status)
}

func (s *ShiftService) ApproveSwapRequest(ctx context.Context, uuid string, approverID int64, notes string) error {
	request, err := s.shiftRepo.FindSwapRequestByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.NotFound("Swap request")
		}
		return apperrors.InternalServer(err)
	}

	if request.Status != entity.SwapStatusPending {
		return apperrors.BadRequest("Swap request is not pending")
	}

	now := time.Now()
	request.Status = entity.SwapStatusApproved
	request.ApprovedBy = &approverID
	request.ApprovalNotes = notes
	request.ApprovedAt = &now

	if err := s.shiftRepo.UpdateSwapRequest(ctx, request); err != nil {
		return apperrors.InternalServer(err)
	}

	// Swap the schedules
	requesterSchedule, _ := s.shiftRepo.FindScheduleByID(ctx, request.RequesterScheduleID)
	targetSchedule, _ := s.shiftRepo.FindScheduleByID(ctx, request.TargetScheduleID)

	if requesterSchedule != nil && targetSchedule != nil {
		// Swap employee IDs
		requesterSchedule.EmployeeID, targetSchedule.EmployeeID = targetSchedule.EmployeeID, requesterSchedule.EmployeeID
		_ = s.shiftRepo.UpdateSchedule(ctx, requesterSchedule)
		_ = s.shiftRepo.UpdateSchedule(ctx, targetSchedule)
	}

	return nil
}

func (s *ShiftService) RejectSwapRequest(ctx context.Context, uuid string, rejecterID int64, notes string) error {
	request, err := s.shiftRepo.FindSwapRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Swap request")
	}

	if request.Status != entity.SwapStatusPending {
		return apperrors.BadRequest("Swap request is not pending")
	}

	now := time.Now()
	request.Status = entity.SwapStatusRejected
	request.ApprovedBy = &rejecterID
	request.ApprovalNotes = notes
	request.ApprovedAt = &now

	return s.shiftRepo.UpdateSwapRequest(ctx, request)
}
