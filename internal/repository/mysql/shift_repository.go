package mysql

import (
	"context"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"

	"gorm.io/gorm"
)

type shiftRepository struct {
	db *gorm.DB
}

// NewShiftRepository creates a new shift repository
func NewShiftRepository(db *gorm.DB) repository.ShiftRepository {
	return &shiftRepository{db: db}
}

// Shift Types

func (r *shiftRepository) CreateType(ctx context.Context, st *entity.ShiftType) error {
	return r.db.WithContext(ctx).Create(st).Error
}

func (r *shiftRepository) FindTypeByID(ctx context.Context, id int64) (*entity.ShiftType, error) {
	var st entity.ShiftType
	err := r.db.WithContext(ctx).First(&st, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *shiftRepository) FindTypeByUUID(ctx context.Context, uuid string) (*entity.ShiftType, error) {
	var st entity.ShiftType
	err := r.db.WithContext(ctx).First(&st, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *shiftRepository) FindTypeByCode(ctx context.Context, code string) (*entity.ShiftType, error) {
	var st entity.ShiftType
	err := r.db.WithContext(ctx).First(&st, "code = ?", code).Error
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *shiftRepository) FindAllTypes(ctx context.Context) ([]entity.ShiftType, error) {
	var types []entity.ShiftType
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("name ASC").Find(&types).Error
	return types, err
}

func (r *shiftRepository) UpdateType(ctx context.Context, st *entity.ShiftType) error {
	return r.db.WithContext(ctx).Save(st).Error
}

func (r *shiftRepository) DeleteType(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&entity.ShiftType{}, "id = ?", id).Error
}

// Shift Schedules

func (r *shiftRepository) CreateSchedule(ctx context.Context, ss *entity.ShiftSchedule) error {
	return r.db.WithContext(ctx).Create(ss).Error
}

func (r *shiftRepository) CreateScheduleBulk(ctx context.Context, schedules []entity.ShiftSchedule) error {
	return r.db.WithContext(ctx).CreateInBatches(schedules, 100).Error
}

func (r *shiftRepository) FindScheduleByID(ctx context.Context, id int64) (*entity.ShiftSchedule, error) {
	var ss entity.ShiftSchedule
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("ShiftType").
		First(&ss, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &ss, nil
}

func (r *shiftRepository) FindScheduleByUUID(ctx context.Context, uuid string) (*entity.ShiftSchedule, error) {
	var ss entity.ShiftSchedule
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("ShiftType").
		First(&ss, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &ss, nil
}

func (r *shiftRepository) FindScheduleByEmployeeAndDate(ctx context.Context, employeeID int64, date string) (*entity.ShiftSchedule, error) {
	var ss entity.ShiftSchedule
	err := r.db.WithContext(ctx).
		Preload("ShiftType").
		First(&ss, "employee_id = ? AND schedule_date = ?", employeeID, date).Error
	if err != nil {
		return nil, err
	}
	return &ss, nil
}

func (r *shiftRepository) FindSchedules(ctx context.Context, page, limit int, employeeID int64, startDate, endDate, status string) ([]entity.ShiftSchedule, int64, error) {
	var schedules []entity.ShiftSchedule
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.ShiftSchedule{})

	if employeeID > 0 {
		query = query.Where("employee_id = ?", employeeID)
	}

	if startDate != "" {
		query = query.Where("schedule_date >= ?", startDate)
	}

	if endDate != "" {
		query = query.Where("schedule_date <= ?", endDate)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Employee").
		Preload("ShiftType").
		Offset(offset).
		Limit(limit).
		Order("schedule_date ASC").
		Find(&schedules).Error

	return schedules, total, err
}

func (r *shiftRepository) UpdateSchedule(ctx context.Context, ss *entity.ShiftSchedule) error {
	return r.db.WithContext(ctx).Save(ss).Error
}

func (r *shiftRepository) PublishSchedules(ctx context.Context, ids []int64) error {
	return r.db.WithContext(ctx).Model(&entity.ShiftSchedule{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"status":       entity.ShiftStatusPublished,
			"published_at": gorm.Expr("NOW()"),
		}).Error
}

// Swap Requests

func (r *shiftRepository) CreateSwapRequest(ctx context.Context, req *entity.ShiftSwapRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *shiftRepository) FindSwapRequestByID(ctx context.Context, id int64) (*entity.ShiftSwapRequest, error) {
	var req entity.ShiftSwapRequest
	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("RequesterSchedule").
		Preload("TargetEmployee").
		Preload("TargetSchedule").
		First(&req, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *shiftRepository) FindSwapRequestByUUID(ctx context.Context, uuid string) (*entity.ShiftSwapRequest, error) {
	var req entity.ShiftSwapRequest
	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("RequesterSchedule").
		Preload("TargetEmployee").
		Preload("TargetSchedule").
		First(&req, "uuid = ?", uuid).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *shiftRepository) FindSwapRequests(ctx context.Context, page, limit int, employeeID int64, status string) ([]entity.ShiftSwapRequest, int64, error) {
	var requests []entity.ShiftSwapRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.ShiftSwapRequest{})

	if employeeID > 0 {
		query = query.Where("requester_id = ? OR target_employee_id = ?", employeeID, employeeID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		Preload("Requester").
		Preload("RequesterSchedule.ShiftType").
		Preload("TargetEmployee").
		Preload("TargetSchedule.ShiftType").
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&requests).Error

	return requests, total, err
}

func (r *shiftRepository) UpdateSwapRequest(ctx context.Context, req *entity.ShiftSwapRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}
