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

// LeaveService handles leave business logic
type LeaveService struct {
	leaveRepo        repository.LeaveRepository
	employeeRepo     repository.EmployeeRepository
	notificationRepo repository.NotificationRepository
}

// NewLeaveService creates a new leave service
func NewLeaveService(
	leaveRepo repository.LeaveRepository,
	employeeRepo repository.EmployeeRepository,
	notificationRepo repository.NotificationRepository,
) *LeaveService {
	return &LeaveService{
		leaveRepo:        leaveRepo,
		employeeRepo:     employeeRepo,
		notificationRepo: notificationRepo,
	}
}

// Leave Types

func (s *LeaveService) GetAllTypes(ctx context.Context) ([]entity.LeaveType, error) {
	return s.leaveRepo.FindAllTypes(ctx)
}

func (s *LeaveService) CreateType(ctx context.Context, lt *entity.LeaveType) error {
	_, err := s.leaveRepo.FindTypeByCode(ctx, lt.Code)
	if err == nil {
		return apperrors.Conflict("Leave type code already exists")
	}
	return s.leaveRepo.CreateType(ctx, lt)
}

func (s *LeaveService) UpdateType(ctx context.Context, uuid string, lt *entity.LeaveType) error {
	existing, err := s.leaveRepo.FindTypeByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Leave type")
	}
	lt.ID = existing.ID
	lt.UUID = existing.UUID
	return s.leaveRepo.UpdateType(ctx, lt)
}

// Leave Quotas

func (s *LeaveService) GetQuotas(ctx context.Context, employeeID int64, year int) ([]entity.LeaveQuota, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	return s.leaveRepo.FindQuotasByEmployee(ctx, employeeID, year)
}

func (s *LeaveService) GetBalance(ctx context.Context, employeeID int64) ([]entity.LeaveQuota, error) {
	year := time.Now().Year()
	return s.leaveRepo.FindQuotasByEmployee(ctx, employeeID, year)
}

// Leave Requests

type CreateLeaveRequestInput struct {
	EmployeeID       int64
	LeaveTypeUUID    string
	StartDate        string
	EndDate          string
	Reason           string
	DocumentURL      string
	EmergencyContact string
	EmergencyPhone   string
}

func (s *LeaveService) CreateRequest(ctx context.Context, input *CreateLeaveRequestInput, managerUserID *int64) (*entity.LeaveRequest, error) {
	// Get leave type by UUID
	leaveType, err := s.leaveRepo.FindTypeByUUID(ctx, input.LeaveTypeUUID)
	if err != nil {
		return nil, apperrors.NotFound("Leave type")
	}

	// Check if document is required
	if leaveType.RequiresDocument && input.DocumentURL == "" {
		return nil, apperrors.Validation("Document is required for this leave type")
	}

	// Calculate total days
	startDate, _ := time.Parse("2006-01-02", input.StartDate)
	endDate, _ := time.Parse("2006-01-02", input.EndDate)
	totalDays := int(endDate.Sub(startDate).Hours()/24) + 1

	// Check blackout dates
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		blackout, _ := s.leaveRepo.FindBlackoutDate(ctx, dateStr)
		if blackout != nil {
			return nil, apperrors.Validation("Leave request includes blackout date: " + dateStr)
		}
	}

	// Check leave quota
	year := startDate.Year()
	quota, err := s.leaveRepo.FindQuotaByEmployeeAndType(ctx, input.EmployeeID, leaveType.ID, year)
	if err != nil {
		// Create quota if not exists
		quota = &entity.LeaveQuota{
			EmployeeID:     input.EmployeeID,
			LeaveTypeID:    leaveType.ID,
			Year:           year,
			TotalQuota:     leaveType.Quota,
			UsedQuota:      0,
			RemainingQuota: leaveType.Quota,
		}
		if err := s.leaveRepo.CreateQuota(ctx, quota); err != nil {
			return nil, apperrors.InternalServer(err)
		}
	}

	if quota.RemainingQuota < totalDays {
		return nil, apperrors.Validation("Insufficient leave quota")
	}

	request := &entity.LeaveRequest{
		EmployeeID:        input.EmployeeID,
		LeaveTypeID:       leaveType.ID,
		LeaveQuotaID:      &quota.ID,
		StartDate:         input.StartDate,
		EndDate:           input.EndDate,
		TotalDays:         totalDays,
		Reason:            input.Reason,
		DocumentURL:       input.DocumentURL,
		EmergencyContact:  input.EmergencyContact,
		EmergencyPhone:    input.EmergencyPhone,
		Status:            entity.LeaveStatusPending,
		CurrentApproverID: managerUserID,
	}

	if err := s.leaveRepo.CreateRequest(ctx, request); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	// Create approval flow
	if managerUserID != nil {
		flow := &entity.LeaveApprovalFlow{
			LeaveRequestID: request.ID,
			ApproverID:     *managerUserID,
			ApproverLevel:  1,
			Status:         entity.ApprovalFlowPending,
		}
		_ = s.leaveRepo.CreateApprovalFlow(ctx, flow)

		// Send notification
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *managerUserID,
			Title:         "New Leave Request",
			Message:       "You have a new leave request pending approval",
			Type:          entity.NotificationTypeLeave,
			ReferenceType: "leave_request",
			ReferenceID:   &request.ID,
		})
	}

	return request, nil
}

func (s *LeaveService) GetRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.LeaveRequest, int64, error) {
	return s.leaveRepo.FindRequests(ctx, page, limit, employeeID, status, startDate, endDate)
}

func (s *LeaveService) GetRequestByID(ctx context.Context, id int64) (*entity.LeaveRequest, error) {
	req, err := s.leaveRepo.FindRequestByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Leave request")
		}
		return nil, apperrors.InternalServer(err)
	}
	return req, nil
}

func (s *LeaveService) GetRequestByUUID(ctx context.Context, uuid string) (*entity.LeaveRequest, error) {
	req, err := s.leaveRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Leave request")
		}
		return nil, apperrors.InternalServer(err)
	}
	return req, nil
}

func (s *LeaveService) ApproveRequest(ctx context.Context, uuid string, approverID int64, notes string) error {
	request, err := s.leaveRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Leave request")
	}

	if request.Status != entity.LeaveStatusPending {
		return apperrors.BadRequest("Leave request is not pending")
	}

	now := time.Now()
	request.Status = entity.LeaveStatusApproved
	request.ApprovedBy = &approverID
	request.ApprovalNotes = notes
	request.ApprovedAt = &now

	if err := s.leaveRepo.UpdateRequest(ctx, request); err != nil {
		return apperrors.InternalServer(err)
	}

	// Deduct quota
	if request.LeaveQuotaID != nil {
		quota, _ := s.leaveRepo.FindQuotaByID(ctx, *request.LeaveQuotaID)
		if quota != nil {
			quota.UsedQuota += request.TotalDays
			quota.RemainingQuota -= request.TotalDays
			_ = s.leaveRepo.UpdateQuota(ctx, quota)
		}
	}

	// Send notification to employee
	emp, _ := s.employeeRepo.FindByID(ctx, request.EmployeeID)
	if emp != nil && emp.UserID != nil {
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *emp.UserID,
			Title:         "Leave Request Approved",
			Message:       "Your leave request has been approved",
			Type:          entity.NotificationTypeLeave,
			ReferenceType: "leave_request",
			ReferenceID:   &request.ID,
		})
	}

	return nil
}

func (s *LeaveService) RejectRequest(ctx context.Context, uuid string, rejecterID int64, notes string) error {
	request, err := s.leaveRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Leave request")
	}

	if request.Status != entity.LeaveStatusPending {
		return apperrors.BadRequest("Leave request is not pending")
	}

	now := time.Now()
	request.Status = entity.LeaveStatusRejected
	request.RejectedBy = &rejecterID
	request.ApprovalNotes = notes
	request.RejectedAt = &now

	if err := s.leaveRepo.UpdateRequest(ctx, request); err != nil {
		return apperrors.InternalServer(err)
	}

	// Send notification
	emp, _ := s.employeeRepo.FindByID(ctx, request.EmployeeID)
	if emp != nil && emp.UserID != nil {
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *emp.UserID,
			Title:         "Leave Request Rejected",
			Message:       "Your leave request has been rejected: " + notes,
			Type:          entity.NotificationTypeLeave,
			ReferenceType: "leave_request",
			ReferenceID:   &request.ID,
		})
	}

	return nil
}

func (s *LeaveService) CancelRequest(ctx context.Context, uuid string, employeeID int64) error {
	request, err := s.leaveRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Leave request")
	}

	if request.EmployeeID != employeeID {
		return apperrors.Forbidden("Cannot cancel another employee's leave request")
	}

	if request.Status != entity.LeaveStatusPending && request.Status != entity.LeaveStatusApproved {
		return apperrors.BadRequest("Cannot cancel this leave request")
	}

	// If approved, restore quota
	if request.Status == entity.LeaveStatusApproved && request.LeaveQuotaID != nil {
		quota, _ := s.leaveRepo.FindQuotaByID(ctx, *request.LeaveQuotaID)
		if quota != nil {
			quota.UsedQuota -= request.TotalDays
			quota.RemainingQuota += request.TotalDays
			_ = s.leaveRepo.UpdateQuota(ctx, quota)
		}
	}

	now := time.Now()
	request.Status = entity.LeaveStatusCancelled
	request.CancelledAt = &now

	return s.leaveRepo.UpdateRequest(ctx, request)
}

func (s *LeaveService) GetCalendar(ctx context.Context, startDate, endDate string, departmentID int64) ([]entity.LeaveRequest, error) {
	return s.leaveRepo.FindApprovedLeavesByDateRange(ctx, startDate, endDate, departmentID)
}

func (s *LeaveService) CountPending(ctx context.Context) (int64, error) {
	return s.leaveRepo.CountPendingRequests(ctx)
}
