package handler

import (
	"hris-backend/internal/domain/entity"
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ShiftHandler handles shift HTTP requests
type ShiftHandler struct {
	service         *service.ShiftService
	employeeService *service.EmployeeService
}

// NewShiftHandler creates a new shift handler
func NewShiftHandler(service *service.ShiftService, employeeService *service.EmployeeService) *ShiftHandler {
	return &ShiftHandler{service: service, employeeService: employeeService}
}

// Shift Types

func (h *ShiftHandler) GetAllTypes(c *gin.Context) {
	types, err := h.service.GetAllTypes(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	utils.SuccessResponse(c, "Shift types retrieved successfully", types)
}

type CreateShiftTypeRequest struct {
	Name           string  `json:"name" validate:"required"`
	Code           string  `json:"code" validate:"required"`
	StartTime      string  `json:"start_time" validate:"required"`
	EndTime        string  `json:"end_time" validate:"required"`
	BreakDuration  int     `json:"break_duration"`
	GracePeriod    int     `json:"grace_period"`
	ShiftAllowance float64 `json:"shift_allowance"`
	IsNightShift   bool    `json:"is_night_shift"`
	ColorCode      string  `json:"color_code"`
	Description    string  `json:"description"`
}

func (h *ShiftHandler) CreateType(c *gin.Context) {
	var req CreateShiftTypeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	st := &entity.ShiftType{
		Name:           req.Name,
		Code:           req.Code,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		BreakDuration:  req.BreakDuration,
		GracePeriod:    req.GracePeriod,
		ShiftAllowance: req.ShiftAllowance,
		IsNightShift:   req.IsNightShift,
		ColorCode:      req.ColorCode,
		Description:    req.Description,
		IsActive:       true,
	}

	if err := h.service.CreateType(c.Request.Context(), st); err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Shift type created successfully", st)
}

func (h *ShiftHandler) UpdateType(c *gin.Context) {
	uuid := c.Param("id")

	var req CreateShiftTypeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	st := &entity.ShiftType{
		Name:           req.Name,
		Code:           req.Code,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		BreakDuration:  req.BreakDuration,
		GracePeriod:    req.GracePeriod,
		ShiftAllowance: req.ShiftAllowance,
		IsNightShift:   req.IsNightShift,
		ColorCode:      req.ColorCode,
		Description:    req.Description,
	}

	if err := h.service.UpdateType(c.Request.Context(), uuid, st); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Shift type updated successfully", st)
}

func (h *ShiftHandler) DeleteType(c *gin.Context) {
	uuid := c.Param("id")

	if err := h.service.DeleteType(c.Request.Context(), uuid); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Shift type deleted successfully", nil)
}

// Shift Schedules

type CreateScheduleRequest struct {
	EmployeeID  string `json:"employee_id" validate:"required"`   // UUID
	ShiftTypeID string `json:"shift_type_id" validate:"required"` // UUID
	Date        string `json:"date" validate:"required"`
	Location    string `json:"location"`
	Notes       string `json:"notes"`
}

func (h *ShiftHandler) CreateSchedule(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req CreateScheduleRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Resolve employee UUID to ID
	emp, err := h.employeeService.GetByUUID(c.Request.Context(), req.EmployeeID)
	if err != nil {
		handleError(c, err)
		return
	}

	schedule, err := h.service.CreateSchedule(c.Request.Context(), &service.CreateScheduleInput{
		EmployeeID:    emp.ID,
		ShiftTypeUUID: req.ShiftTypeID,
		Date:          req.Date,
		Location:      req.Location,
		Notes:         req.Notes,
		CreatedBy:     userID,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Shift schedule created successfully", schedule)
}

func (h *ShiftHandler) GetSchedules(c *gin.Context) {
	pagination := utils.NewPagination(c)
	employeeUUID := c.Query("employee_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	status := c.Query("status")

	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	schedules, total, err := h.service.GetSchedules(c.Request.Context(), pagination.Page, pagination.Limit, employeeID, startDate, endDate, status)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Shift schedules retrieved successfully", schedules, pagination.GetMeta())
}

func (h *ShiftHandler) UpdateSchedule(c *gin.Context) {
	uuid := c.Param("id")

	var req CreateScheduleRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Resolve employee UUID to ID
	emp, err := h.employeeService.GetByUUID(c.Request.Context(), req.EmployeeID)
	if err != nil {
		handleError(c, err)
		return
	}

	ss := &entity.ShiftSchedule{
		EmployeeID:   emp.ID,
		ScheduleDate: req.Date,
		Location:     req.Location,
		Notes:        req.Notes,
	}

	if err := h.service.UpdateSchedule(c.Request.Context(), uuid, ss); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Shift schedule updated successfully", ss)
}

type PublishSchedulesRequest struct {
	IDs []string `json:"ids" validate:"required,min=1"` // UUIDs
}

func (h *ShiftHandler) PublishSchedules(c *gin.Context) {
	var req PublishSchedulesRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// For publish, convert UUIDs to int64 IDs - simplified
	// In production, would resolve each UUID
	var ids []int64
	// TODO: resolve UUIDs to IDs

	if err := h.service.PublishSchedules(c.Request.Context(), ids); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Shift schedules published successfully", nil)
}

func (h *ShiftHandler) GetCalendar(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	employeeUUID := c.Query("employee_id")

	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	schedules, err := h.service.GetCalendar(c.Request.Context(), startDate, endDate, employeeID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Shift calendar retrieved successfully", schedules)
}

// Swap Requests

type CreateSwapRequest struct {
	RequesterScheduleID string `json:"requester_schedule_id" validate:"required"` // UUID
	TargetEmployeeID    string `json:"target_employee_id" validate:"required"`    // UUID
	TargetScheduleID    string `json:"target_schedule_id" validate:"required"`    // UUID
	Reason              string `json:"reason"`
}

func (h *ShiftHandler) CreateSwapRequest(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req CreateSwapRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Get requester employee
	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	// Get target employee
	targetEmp, err := h.employeeService.GetByUUID(c.Request.Context(), req.TargetEmployeeID)
	if err != nil {
		handleError(c, err)
		return
	}

	swapRequest, err := h.service.CreateSwapRequest(c.Request.Context(), &service.CreateSwapRequestInput{
		RequesterID:           emp.ID,
		RequesterScheduleUUID: req.RequesterScheduleID,
		TargetEmployeeID:      targetEmp.ID,
		TargetScheduleUUID:    req.TargetScheduleID,
		Reason:                req.Reason,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Swap request created successfully", swapRequest)
}

func (h *ShiftHandler) GetSwapRequests(c *gin.Context) {
	pagination := utils.NewPagination(c)
	employeeUUID := c.Query("employee_id")
	status := c.Query("status")

	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	requests, total, err := h.service.GetSwapRequests(c.Request.Context(), pagination.Page, pagination.Limit, employeeID, status)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Swap requests retrieved successfully", requests, pagination.GetMeta())
}

func (h *ShiftHandler) ApproveSwapRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.ApproveSwapRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Swap request approved successfully", nil)
}

func (h *ShiftHandler) RejectSwapRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.RejectSwapRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Swap request rejected successfully", nil)
}
