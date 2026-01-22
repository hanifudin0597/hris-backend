package handler

import (
	"hris-backend/internal/domain/entity"
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// LeaveHandler handles leave HTTP requests
type LeaveHandler struct {
	service         *service.LeaveService
	employeeService *service.EmployeeService
}

// NewLeaveHandler creates a new leave handler
func NewLeaveHandler(service *service.LeaveService, employeeService *service.EmployeeService) *LeaveHandler {
	return &LeaveHandler{service: service, employeeService: employeeService}
}

// GetAllTypes retrieves all leave types
func (h *LeaveHandler) GetAllTypes(c *gin.Context) {
	types, err := h.service.GetAllTypes(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	utils.SuccessResponse(c, "Leave types retrieved successfully", types)
}

// CreateTypeRequest represents create leave type request body
type CreateLeaveTypeRequest struct {
	Name               string `json:"name" validate:"required"`
	Code               string `json:"code" validate:"required"`
	Quota              int    `json:"quota" validate:"required,min=1"`
	IsPaid             bool   `json:"is_paid"`
	RequiresDocument   bool   `json:"requires_document"`
	MaxConsecutiveDays *int   `json:"max_consecutive_days"`
	MinNoticeDays      int    `json:"min_notice_days"`
	Description        string `json:"description"`
	ColorCode          string `json:"color_code"`
}

// CreateType creates a new leave type
func (h *LeaveHandler) CreateType(c *gin.Context) {
	var req CreateLeaveTypeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	lt := &entity.LeaveType{
		Name:               req.Name,
		Code:               req.Code,
		Quota:              req.Quota,
		IsPaid:             req.IsPaid,
		RequiresDocument:   req.RequiresDocument,
		MaxConsecutiveDays: req.MaxConsecutiveDays,
		MinNoticeDays:      req.MinNoticeDays,
		Description:        req.Description,
		ColorCode:          req.ColorCode,
		IsActive:           true,
	}

	if err := h.service.CreateType(c.Request.Context(), lt); err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Leave type created successfully", lt)
}

// UpdateType updates a leave type
func (h *LeaveHandler) UpdateType(c *gin.Context) {
	uuid := c.Param("id")

	var req CreateLeaveTypeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	lt := &entity.LeaveType{
		Name:               req.Name,
		Code:               req.Code,
		Quota:              req.Quota,
		IsPaid:             req.IsPaid,
		RequiresDocument:   req.RequiresDocument,
		MaxConsecutiveDays: req.MaxConsecutiveDays,
		MinNoticeDays:      req.MinNoticeDays,
		Description:        req.Description,
		ColorCode:          req.ColorCode,
	}

	if err := h.service.UpdateType(c.Request.Context(), uuid, lt); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave type updated successfully", lt)
}

// GetQuotas retrieves leave quotas for an employee
func (h *LeaveHandler) GetQuotas(c *gin.Context) {
	userID := middleware.GetUserID(c)
	employeeUUID := c.Query("employee_id")

	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	} else {
		emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	quotas, err := h.service.GetQuotas(c.Request.Context(), employeeID, 0)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave quotas retrieved successfully", quotas)
}

// GetBalance retrieves leave balance for current user
func (h *LeaveHandler) GetBalance(c *gin.Context) {
	userID := middleware.GetUserID(c)

	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	quotas, err := h.service.GetBalance(c.Request.Context(), emp.ID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave balance retrieved successfully", quotas)
}

// CreateRequestInput represents create leave request body
type CreateLeaveRequest struct {
	LeaveTypeID      string `json:"leave_type_id" validate:"required"` // UUID
	StartDate        string `json:"start_date" validate:"required"`
	EndDate          string `json:"end_date" validate:"required"`
	Reason           string `json:"reason" validate:"required"`
	DocumentURL      string `json:"document_url"`
	EmergencyContact string `json:"emergency_contact"`
	EmergencyPhone   string `json:"emergency_phone"`
}

// CreateRequest creates a new leave request
func (h *LeaveHandler) CreateRequest(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req CreateLeaveRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Get employee from user
	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	// In production, get manager's user ID from employee record
	var managerUserID *int64

	request, err := h.service.CreateRequest(c.Request.Context(), &service.CreateLeaveRequestInput{
		EmployeeID:       emp.ID,
		LeaveTypeUUID:    req.LeaveTypeID,
		StartDate:        req.StartDate,
		EndDate:          req.EndDate,
		Reason:           req.Reason,
		DocumentURL:      req.DocumentURL,
		EmergencyContact: req.EmergencyContact,
		EmergencyPhone:   req.EmergencyPhone,
	}, managerUserID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Leave request created successfully", request)
}

// GetRequests retrieves leave requests
func (h *LeaveHandler) GetRequests(c *gin.Context) {
	pagination := utils.NewPagination(c)
	employeeUUID := c.Query("employee_id")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	requests, total, err := h.service.GetRequests(c.Request.Context(), pagination.Page, pagination.Limit, employeeID, status, startDate, endDate)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Leave requests retrieved successfully", requests, pagination.GetMeta())
}

// GetRequestByID retrieves a leave request by UUID
func (h *LeaveHandler) GetRequestByID(c *gin.Context) {
	uuid := c.Param("id")

	request, err := h.service.GetRequestByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave request retrieved successfully", request)
}

// ApprovalRequest represents approval request body
type ApprovalRequest struct {
	Notes string `json:"notes"`
}

// ApproveRequest approves a leave request
func (h *LeaveHandler) ApproveRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.ApproveRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave request approved successfully", nil)
}

// RejectRequest rejects a leave request
func (h *LeaveHandler) RejectRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.RejectRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave request rejected successfully", nil)
}

// CancelRequest cancels a leave request
func (h *LeaveHandler) CancelRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	// Get employee from user
	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	if err := h.service.CancelRequest(c.Request.Context(), uuid, emp.ID); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave request cancelled successfully", nil)
}

// GetCalendar retrieves leave calendar
func (h *LeaveHandler) GetCalendar(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	departmentUUID := c.Query("department_id")

	var departmentID int64
	// In production, resolve department UUID to ID

	_ = departmentUUID // Use if needed

	leaves, err := h.service.GetCalendar(c.Request.Context(), startDate, endDate, departmentID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Leave calendar retrieved successfully", leaves)
}
