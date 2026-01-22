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

// OvertimeService handles overtime business logic
type OvertimeService struct {
	overtimeRepo     repository.OvertimeRepository
	employeeRepo     repository.EmployeeRepository
	notificationRepo repository.NotificationRepository
}

// NewOvertimeService creates a new overtime service
func NewOvertimeService(
	overtimeRepo repository.OvertimeRepository,
	employeeRepo repository.EmployeeRepository,
	notificationRepo repository.NotificationRepository,
) *OvertimeService {
	return &OvertimeService{
		overtimeRepo:     overtimeRepo,
		employeeRepo:     employeeRepo,
		notificationRepo: notificationRepo,
	}
}

// Policies

func (s *OvertimeService) GetAllPolicies(ctx context.Context) ([]entity.OvertimePolicy, error) {
	return s.overtimeRepo.FindAllPolicies(ctx)
}

func (s *OvertimeService) CreatePolicy(ctx context.Context, op *entity.OvertimePolicy) error {
	return s.overtimeRepo.CreatePolicy(ctx, op)
}

// Requests

type CreateOvertimeRequestInput struct {
	EmployeeID      int64
	OvertimeDate    string
	StartTime       string
	EndTime         string
	OvertimeType    string
	ProjectName     string
	TaskDescription string
	DocumentURL     string
}

func (s *OvertimeService) CreateRequest(ctx context.Context, input *CreateOvertimeRequestInput, managerUserID *int64) (*entity.OvertimeRequest, error) {
	// Parse times to calculate duration
	start, _ := time.Parse("15:04", input.StartTime)
	end, _ := time.Parse("15:04", input.EndTime)
	duration := int(end.Sub(start).Minutes())
	if duration < 0 {
		duration += 24 * 60 // Handle overnight
	}

	// Get applicable policy
	policy, err := s.overtimeRepo.FindPolicyByType(ctx, input.OvertimeType)
	var policyID *int64
	var rateMultiplier *float64
	if err == nil {
		policyID = &policy.ID
		rateMultiplier = &policy.RateMultiplier

		// Validate duration
		if duration < policy.MinDuration {
			return nil, apperrors.Validation("Overtime duration is below minimum")
		}
		if duration > policy.MaxDuration {
			return nil, apperrors.Validation("Overtime duration exceeds maximum")
		}
	}

	// Calculate hours
	calculatedHours := float64(duration) / 60.0

	request := &entity.OvertimeRequest{
		EmployeeID:        input.EmployeeID,
		OvertimeDate:      input.OvertimeDate,
		StartTime:         input.StartTime,
		EndTime:           input.EndTime,
		Duration:          duration,
		OvertimePolicyID:  policyID,
		OvertimeType:      input.OvertimeType,
		ProjectName:       input.ProjectName,
		TaskDescription:   input.TaskDescription,
		DocumentURL:       input.DocumentURL,
		RateMultiplier:    rateMultiplier,
		CalculatedHours:   &calculatedHours,
		Status:            entity.OvertimeStatusPending,
		CurrentApproverID: managerUserID,
	}

	if err := s.overtimeRepo.CreateRequest(ctx, request); err != nil {
		return nil, apperrors.InternalServer(err)
	}

	// Create approval flow and notification
	if managerUserID != nil {
		flow := &entity.OvertimeApprovalFlow{
			OvertimeRequestID: request.ID,
			ApproverID:        *managerUserID,
			ApproverLevel:     1,
			Status:            entity.ApprovalFlowPending,
		}
		_ = s.overtimeRepo.CreateApprovalFlow(ctx, flow)

		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *managerUserID,
			Title:         "New Overtime Request",
			Message:       "You have a new overtime request pending approval",
			Type:          entity.NotificationTypeOvertime,
			ReferenceType: "overtime_request",
			ReferenceID:   &request.ID,
		})
	}

	return request, nil
}

func (s *OvertimeService) GetRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.OvertimeRequest, int64, error) {
	return s.overtimeRepo.FindRequests(ctx, page, limit, employeeID, status, startDate, endDate)
}

func (s *OvertimeService) GetRequestByID(ctx context.Context, id int64) (*entity.OvertimeRequest, error) {
	req, err := s.overtimeRepo.FindRequestByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Overtime request")
		}
		return nil, apperrors.InternalServer(err)
	}
	return req, nil
}

func (s *OvertimeService) GetRequestByUUID(ctx context.Context, uuid string) (*entity.OvertimeRequest, error) {
	req, err := s.overtimeRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Overtime request")
		}
		return nil, apperrors.InternalServer(err)
	}
	return req, nil
}

func (s *OvertimeService) ApproveRequest(ctx context.Context, uuid string, approverID int64, notes string) error {
	request, err := s.overtimeRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Overtime request")
	}

	if request.Status != entity.OvertimeStatusPending {
		return apperrors.BadRequest("Overtime request is not pending")
	}

	now := time.Now()
	request.Status = entity.OvertimeStatusApproved
	request.ApprovedBy = &approverID
	request.ApprovalNotes = notes
	request.ApprovedAt = &now

	if err := s.overtimeRepo.UpdateRequest(ctx, request); err != nil {
		return apperrors.InternalServer(err)
	}

	// Notify employee
	emp, _ := s.employeeRepo.FindByID(ctx, request.EmployeeID)
	if emp != nil && emp.UserID != nil {
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *emp.UserID,
			Title:         "Overtime Request Approved",
			Message:       "Your overtime request has been approved",
			Type:          entity.NotificationTypeOvertime,
			ReferenceType: "overtime_request",
			ReferenceID:   &request.ID,
		})
	}

	return nil
}

func (s *OvertimeService) RejectRequest(ctx context.Context, uuid string, rejecterID int64, notes string) error {
	request, err := s.overtimeRepo.FindRequestByUUID(ctx, uuid)
	if err != nil {
		return apperrors.NotFound("Overtime request")
	}

	if request.Status != entity.OvertimeStatusPending {
		return apperrors.BadRequest("Overtime request is not pending")
	}

	now := time.Now()
	request.Status = entity.OvertimeStatusRejected
	request.RejectedBy = &rejecterID
	request.ApprovalNotes = notes
	request.RejectedAt = &now

	if err := s.overtimeRepo.UpdateRequest(ctx, request); err != nil {
		return apperrors.InternalServer(err)
	}

	// Notify employee
	emp, _ := s.employeeRepo.FindByID(ctx, request.EmployeeID)
	if emp != nil && emp.UserID != nil {
		_ = s.notificationRepo.Create(ctx, &entity.Notification{
			UserID:        *emp.UserID,
			Title:         "Overtime Request Rejected",
			Message:       "Your overtime request has been rejected: " + notes,
			Type:          entity.NotificationTypeOvertime,
			ReferenceType: "overtime_request",
			ReferenceID:   &request.ID,
		})
	}

	return nil
}

func (s *OvertimeService) BulkApprove(ctx context.Context, ids []int64, approverID int64) error {
	now := time.Now()
	return s.overtimeRepo.BulkUpdateStatus(ctx, ids, entity.OvertimeStatusApproved, approverID, now)
}

func (s *OvertimeService) GetReports(ctx context.Context, startDate, endDate string, departmentID int64) ([]repository.OvertimeSummary, error) {
	return s.overtimeRepo.GetOvertimeSummary(ctx, startDate, endDate, departmentID)
}

func (s *OvertimeService) CountPending(ctx context.Context) (int64, error) {
	return s.overtimeRepo.CountPendingRequests(ctx)
}
