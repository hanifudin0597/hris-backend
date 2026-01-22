package mysql

import (
	"context"
	"time"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type overtimeRepository struct {
	db *gorm.DB
}

// NewOvertimeRepository creates a new overtime repository
func NewOvertimeRepository(db *gorm.DB) repository.OvertimeRepository {
	return &overtimeRepository{db: db}
}

// Policies

func (r *overtimeRepository) CreatePolicy(ctx context.Context, op *entity.OvertimePolicy) error {
	return r.db.WithContext(ctx).Create(op).Error
}

func (r *overtimeRepository) FindPolicyByID(ctx context.Context, id int64) (*entity.OvertimePolicy, error) {
	var op entity.OvertimePolicy
	err := r.db.WithContext(ctx).First(&op, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &op, nil
}

func (r *overtimeRepository) FindPolicyByUUID(ctx context.Context, uuid string) (*entity.OvertimePolicy, error) {
	var op entity.OvertimePolicy
	err := r.db.WithContext(ctx).First(&op, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &op, nil
}

func (r *overtimeRepository) FindPolicyByType(ctx context.Context, overtimeType string) (*entity.OvertimePolicy, error) {
	var op entity.OvertimePolicy
	err := r.db.WithContext(ctx).First(&op, "overtime_type = ? AND is_active = ?", overtimeType, true).Error
	if err != nil {
		return nil, err
	}
	return &op, nil
}

func (r *overtimeRepository) FindAllPolicies(ctx context.Context) ([]entity.OvertimePolicy, error) {
	var policies []entity.OvertimePolicy
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&policies).Error
	return policies, err
}

func (r *overtimeRepository) UpdatePolicy(ctx context.Context, op *entity.OvertimePolicy) error {
	return r.db.WithContext(ctx).Save(op).Error
}

// Requests

func (r *overtimeRepository) CreateRequest(ctx context.Context, or *entity.OvertimeRequest) error {
	return r.db.WithContext(ctx).Create(or).Error
}

func (r *overtimeRepository) FindRequestByID(ctx context.Context, id int64) (*entity.OvertimeRequest, error) {
	var or entity.OvertimeRequest
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("OvertimePolicy").
		Preload("ApprovalFlows").
		First(&or, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &or, nil
}

func (r *overtimeRepository) FindRequestByUUID(ctx context.Context, uuid string) (*entity.OvertimeRequest, error) {
	var or entity.OvertimeRequest
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("OvertimePolicy").
		Preload("ApprovalFlows").
		First(&or, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &or, nil
}

func (r *overtimeRepository) FindRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.OvertimeRequest, int64, error) {
	var requests []entity.OvertimeRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.OvertimeRequest{})

	if employeeID > 0 {
		query = query.Where("employee_id = ?", employeeID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if startDate != "" {
		query = query.Where("overtime_date >= ?", startDate)
	}

	if endDate != "" {
		query = query.Where("overtime_date <= ?", endDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("OvertimePolicy").
		Offset(offset).
		Limit(limit).
		Order("overtime_date DESC").
		Find(&requests).Error

	return requests, total, err
}

func (r *overtimeRepository) FindPendingByApprover(ctx context.Context, approverID int64, page, limit int) ([]entity.OvertimeRequest, int64, error) {
	var requests []entity.OvertimeRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.OvertimeRequest{}).
		Where("current_approver_id = ? AND status = ?", approverID, entity.OvertimeStatusPending)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("OvertimePolicy").
		Offset(offset).
		Limit(limit).
		Order("overtime_date ASC").
		Find(&requests).Error

	return requests, total, err
}

func (r *overtimeRepository) UpdateRequest(ctx context.Context, or *entity.OvertimeRequest) error {
	return r.db.WithContext(ctx).Save(or).Error
}

func (r *overtimeRepository) BulkUpdateStatus(ctx context.Context, ids []int64, status string, approverID int64, approvedAt time.Time) error {
	updates := map[string]interface{}{
		"status":      status,
		"approved_by": approverID,
		"approved_at": approvedAt,
	}
	return r.db.WithContext(ctx).Model(&entity.OvertimeRequest{}).
		Where("id IN ?", ids).
		Updates(updates).Error
}

// Approval Flow

func (r *overtimeRepository) CreateApprovalFlow(ctx context.Context, flow *entity.OvertimeApprovalFlow) error {
	return r.db.WithContext(ctx).Create(flow).Error
}

func (r *overtimeRepository) FindApprovalFlowsByRequest(ctx context.Context, requestID int64) ([]entity.OvertimeApprovalFlow, error) {
	var flows []entity.OvertimeApprovalFlow
	err := r.db.WithContext(ctx).
		Preload("Approver").
		Where("overtime_request_id = ?", requestID).
		Order("approver_level ASC").
		Find(&flows).Error
	return flows, err
}

func (r *overtimeRepository) UpdateApprovalFlow(ctx context.Context, flow *entity.OvertimeApprovalFlow) error {
	return r.db.WithContext(ctx).Save(flow).Error
}

// Reports

func (r *overtimeRepository) GetOvertimeSummary(ctx context.Context, startDate, endDate string, departmentID int64) ([]repository.OvertimeSummary, error) {
	var summaries []repository.OvertimeSummary

	query := r.db.WithContext(ctx).
		Table("overtime_requests").
		Select("overtime_requests.employee_id, employees.full_name as employee_name, SUM(overtime_requests.calculated_hours) as total_hours, COUNT(*) as total_days").
		Joins("LEFT JOIN employees ON overtime_requests.employee_id = employees.id").
		Where("overtime_requests.status = ?", entity.OvertimeStatusApproved).
		Group("overtime_requests.employee_id, employees.full_name")

	if startDate != "" {
		query = query.Where("overtime_requests.overtime_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("overtime_requests.overtime_date <= ?", endDate)
	}
	if departmentID > 0 {
		query = query.Where("employees.department_id = ?", departmentID)
	}

	err := query.Scan(&summaries).Error
	return summaries, err
}

// Stats

func (r *overtimeRepository) CountPendingRequests(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.OvertimeRequest{}).
		Where("status = ?", entity.OvertimeStatusPending).
		Count(&count).Error
	return count, err
}

func (r *overtimeRepository) CountPendingByApprover(ctx context.Context, approverID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.OvertimeRequest{}).
		Where("current_approver_id = ? AND status = ?", approverID, entity.OvertimeStatusPending).
		Count(&count).Error
	return count, err
}
