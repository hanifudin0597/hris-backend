package mysql

import (
	"context"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type leaveRepository struct {
	db *gorm.DB
}

// NewLeaveRepository creates a new leave repository
func NewLeaveRepository(db *gorm.DB) repository.LeaveRepository {
	return &leaveRepository{db: db}
}

// Leave Types

func (r *leaveRepository) CreateType(ctx context.Context, lt *entity.LeaveType) error {
	return r.db.WithContext(ctx).Create(lt).Error
}

func (r *leaveRepository) FindTypeByID(ctx context.Context, id int64) (*entity.LeaveType, error) {
	var lt entity.LeaveType
	err := r.db.WithContext(ctx).First(&lt, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &lt, nil
}

func (r *leaveRepository) FindTypeByUUID(ctx context.Context, uuid string) (*entity.LeaveType, error) {
	var lt entity.LeaveType
	err := r.db.WithContext(ctx).First(&lt, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &lt, nil
}

func (r *leaveRepository) FindTypeByCode(ctx context.Context, code string) (*entity.LeaveType, error) {
	var lt entity.LeaveType
	err := r.db.WithContext(ctx).First(&lt, "code = ?", code).Error
	if err != nil {
		return nil, err
	}
	return &lt, nil
}

func (r *leaveRepository) FindAllTypes(ctx context.Context) ([]entity.LeaveType, error) {
	var types []entity.LeaveType
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("name ASC").Find(&types).Error
	return types, err
}

func (r *leaveRepository) UpdateType(ctx context.Context, lt *entity.LeaveType) error {
	return r.db.WithContext(ctx).Save(lt).Error
}

// Leave Quotas

func (r *leaveRepository) CreateQuota(ctx context.Context, lq *entity.LeaveQuota) error {
	return r.db.WithContext(ctx).Create(lq).Error
}

func (r *leaveRepository) FindQuotaByID(ctx context.Context, id int64) (*entity.LeaveQuota, error) {
	var lq entity.LeaveQuota
	err := r.db.WithContext(ctx).Preload("LeaveType").First(&lq, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &lq, nil
}

func (r *leaveRepository) FindQuotaByUUID(ctx context.Context, uuid string) (*entity.LeaveQuota, error) {
	var lq entity.LeaveQuota
	err := r.db.WithContext(ctx).Preload("LeaveType").First(&lq, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &lq, nil
}

func (r *leaveRepository) FindQuotasByEmployee(ctx context.Context, employeeID int64, year int) ([]entity.LeaveQuota, error) {
	var quotas []entity.LeaveQuota
	err := r.db.WithContext(ctx).
		Preload("LeaveType").
		Where("employee_id = ? AND year = ?", employeeID, year).
		Find(&quotas).Error
	return quotas, err
}

func (r *leaveRepository) FindQuotaByEmployeeAndType(ctx context.Context, employeeID, leaveTypeID int64, year int) (*entity.LeaveQuota, error) {
	var lq entity.LeaveQuota
	err := r.db.WithContext(ctx).
		First(&lq, "employee_id = ? AND leave_type_id = ? AND year = ?", employeeID, leaveTypeID, year).Error
	if err != nil {
		return nil, err
	}
	return &lq, nil
}

func (r *leaveRepository) UpdateQuota(ctx context.Context, lq *entity.LeaveQuota) error {
	return r.db.WithContext(ctx).Save(lq).Error
}

// Leave Requests

func (r *leaveRepository) CreateRequest(ctx context.Context, lr *entity.LeaveRequest) error {
	return r.db.WithContext(ctx).Create(lr).Error
}

func (r *leaveRepository) FindRequestByID(ctx context.Context, id int64) (*entity.LeaveRequest, error) {
	var lr entity.LeaveRequest
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("LeaveType").
		Preload("ApprovalFlows").
		First(&lr, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &lr, nil
}

func (r *leaveRepository) FindRequestByUUID(ctx context.Context, uuid string) (*entity.LeaveRequest, error) {
	var lr entity.LeaveRequest
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("LeaveType").
		Preload("ApprovalFlows").
		First(&lr, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &lr, nil
}

func (r *leaveRepository) FindRequests(ctx context.Context, page, limit int, employeeID int64, status, startDate, endDate string) ([]entity.LeaveRequest, int64, error) {
	var requests []entity.LeaveRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.LeaveRequest{})

	if employeeID > 0 {
		query = query.Where("employee_id = ?", employeeID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if startDate != "" {
		query = query.Where("start_date >= ?", startDate)
	}

	if endDate != "" {
		query = query.Where("end_date <= ?", endDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("LeaveType").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&requests).Error

	return requests, total, err
}

func (r *leaveRepository) FindPendingByApprover(ctx context.Context, approverID int64, page, limit int) ([]entity.LeaveRequest, int64, error) {
	var requests []entity.LeaveRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.LeaveRequest{}).
		Where("current_approver_id = ? AND status = ?", approverID, entity.LeaveStatusPending)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("LeaveType").
		Offset(offset).
		Limit(limit).
		Order("created_at ASC").
		Find(&requests).Error

	return requests, total, err
}

func (r *leaveRepository) UpdateRequest(ctx context.Context, lr *entity.LeaveRequest) error {
	return r.db.WithContext(ctx).Save(lr).Error
}

// Approval Flow

func (r *leaveRepository) CreateApprovalFlow(ctx context.Context, flow *entity.LeaveApprovalFlow) error {
	return r.db.WithContext(ctx).Create(flow).Error
}

func (r *leaveRepository) FindApprovalFlowsByRequest(ctx context.Context, requestID int64) ([]entity.LeaveApprovalFlow, error) {
	var flows []entity.LeaveApprovalFlow
	err := r.db.WithContext(ctx).
		Preload("Approver").
		Where("leave_request_id = ?", requestID).
		Order("approver_level ASC").
		Find(&flows).Error
	return flows, err
}

func (r *leaveRepository) UpdateApprovalFlow(ctx context.Context, flow *entity.LeaveApprovalFlow) error {
	return r.db.WithContext(ctx).Save(flow).Error
}

// Blackout Dates

func (r *leaveRepository) FindBlackoutDate(ctx context.Context, date string) (*entity.LeaveBlackoutDate, error) {
	var bd entity.LeaveBlackoutDate
	err := r.db.WithContext(ctx).First(&bd, "date = ? AND is_active = ?", date, true).Error
	if err != nil {
		return nil, err
	}
	return &bd, nil
}

func (r *leaveRepository) FindBlackoutDates(ctx context.Context, startDate, endDate string) ([]entity.LeaveBlackoutDate, error) {
	var dates []entity.LeaveBlackoutDate
	query := r.db.WithContext(ctx).Where("is_active = ?", true)

	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}

	err := query.Find(&dates).Error
	return dates, err
}

func (r *leaveRepository) CreateBlackoutDate(ctx context.Context, bd *entity.LeaveBlackoutDate) error {
	return r.db.WithContext(ctx).Create(bd).Error
}

// Calendar

func (r *leaveRepository) FindApprovedLeavesByDateRange(ctx context.Context, startDate, endDate string, departmentID int64) ([]entity.LeaveRequest, error) {
	var requests []entity.LeaveRequest

	query := r.db.WithContext(ctx).
		Joins("LEFT JOIN employees ON leave_requests.employee_id = employees.id").
		Where("leave_requests.status = ?", entity.LeaveStatusApproved).
		Where("leave_requests.start_date <= ? AND leave_requests.end_date >= ?", endDate, startDate)

	if departmentID > 0 {
		query = query.Where("employees.department_id = ?", departmentID)
	}

	err := query.
		Preload("Employee").
		Preload("LeaveType").
		Find(&requests).Error

	return requests, err
}

// Stats

func (r *leaveRepository) CountPendingRequests(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LeaveRequest{}).
		Where("status = ?", entity.LeaveStatusPending).
		Count(&count).Error
	return count, err
}

func (r *leaveRepository) CountPendingByApprover(ctx context.Context, approverID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LeaveRequest{}).
		Where("current_approver_id = ? AND status = ?", approverID, entity.LeaveStatusPending).
		Count(&count).Error
	return count, err
}
