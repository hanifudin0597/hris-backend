package handler

import (
	"strconv"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// OvertimeHandler handles overtime HTTP requests
type OvertimeHandler struct {
	service         *service.OvertimeService
	employeeService *service.EmployeeService
}

// NewOvertimeHandler creates a new overtime handler
func NewOvertimeHandler(service *service.OvertimeService, employeeService *service.EmployeeService) *OvertimeHandler {
	return &OvertimeHandler{service: service, employeeService: employeeService}
}

// GetAllPolicies retrieves all overtime policies
func (h *OvertimeHandler) GetAllPolicies(c *gin.Context) {
	policies, err := h.service.GetAllPolicies(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	utils.SuccessResponse(c, "Overtime policies retrieved successfully", policies)
}

// CreatePolicyRequest represents create overtime policy request body
type CreateOvertimePolicyRequest struct {
	Name             string  `json:"name" validate:"required"`
	OvertimeType     string  `json:"overtime_type" validate:"required,oneof=weekday weekend holiday"`
	RateMultiplier   float64 `json:"rate_multiplier" validate:"required,min=1"`
	MinDuration      int     `json:"min_duration"`
	MaxDuration      int     `json:"max_duration"`
	RoundingMinutes  int     `json:"rounding_minutes"`
	RequiresApproval bool    `json:"requires_approval"`
	ApprovalLevels   int     `json:"approval_levels"`
}

// CreatePolicy creates a new overtime policy
func (h *OvertimeHandler) CreatePolicy(c *gin.Context) {
	var req CreateOvertimePolicyRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	policy := &entity.OvertimePolicy{
		Name:             req.Name,
		OvertimeType:     req.OvertimeType,
		RateMultiplier:   req.RateMultiplier,
		MinDuration:      req.MinDuration,
		MaxDuration:      req.MaxDuration,
		RoundingMinutes:  req.RoundingMinutes,
		RequiresApproval: req.RequiresApproval,
		ApprovalLevels:   req.ApprovalLevels,
		IsActive:         true,
	}

	if err := h.service.CreatePolicy(c.Request.Context(), policy); err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Overtime policy created successfully", policy)
}

// CreateOvertimeRequestInput represents create overtime request body
type CreateOvertimeRequestInput struct {
	OvertimeDate    string `json:"overtime_date" validate:"required"`
	StartTime       string `json:"start_time" validate:"required"`
	EndTime         string `json:"end_time" validate:"required"`
	OvertimeType    string `json:"overtime_type" validate:"required,oneof=weekday weekend holiday"`
	ProjectName     string `json:"project_name"`
	TaskDescription string `json:"task_description" validate:"required"`
	DocumentURL     string `json:"document_url"`
}

// CreateRequest creates a new overtime request
func (h *OvertimeHandler) CreateRequest(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req CreateOvertimeRequestInput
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

	var managerUserID *int64

	request, err := h.service.CreateRequest(c.Request.Context(), &service.CreateOvertimeRequestInput{
		EmployeeID:      emp.ID,
		OvertimeDate:    req.OvertimeDate,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		OvertimeType:    req.OvertimeType,
		ProjectName:     req.ProjectName,
		TaskDescription: req.TaskDescription,
		DocumentURL:     req.DocumentURL,
	}, managerUserID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Overtime request created successfully", request)
}

// GetRequests retrieves overtime requests
func (h *OvertimeHandler) GetRequests(c *gin.Context) {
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
	utils.PaginatedResponse(c, "Overtime requests retrieved successfully", requests, pagination.GetMeta())
}

// GetRequestByID retrieves an overtime request by UUID
func (h *OvertimeHandler) GetRequestByID(c *gin.Context) {
	uuid := c.Param("id")

	request, err := h.service.GetRequestByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Overtime request retrieved successfully", request)
}

// ApproveRequest approves an overtime request
func (h *OvertimeHandler) ApproveRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.ApproveRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Overtime request approved successfully", nil)
}

// RejectRequest rejects an overtime request
func (h *OvertimeHandler) RejectRequest(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req ApprovalRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.RejectRequest(c.Request.Context(), uuid, userID, req.Notes); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Overtime request rejected successfully", nil)
}

// BulkApproveRequest represents bulk approve request body
type BulkApproveRequest struct {
	IDs []string `json:"ids" validate:"required,min=1"` // UUIDs - needs conversion
}

// BulkApprove approves multiple overtime requests
func (h *OvertimeHandler) BulkApprove(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req BulkApproveRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Convert string UUIDs to int64 IDs by looking up each request
	var ids []int64
	for _, uuid := range req.IDs {
		request, err := h.service.GetRequestByUUID(c.Request.Context(), uuid)
		if err == nil {
			ids = append(ids, request.ID)
		}
	}

	if err := h.service.BulkApprove(c.Request.Context(), ids, userID); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Overtime requests approved successfully", nil)
}

// GetReports retrieves overtime reports
func (h *OvertimeHandler) GetReports(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	departmentIDStr := c.Query("department_id")

	var departmentID int64
	if departmentIDStr != "" {
		if id, err := strconv.ParseInt(departmentIDStr, 10, 64); err == nil {
			departmentID = id
		}
	}

	reports, err := h.service.GetReports(c.Request.Context(), startDate, endDate, departmentID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Overtime reports retrieved successfully", reports)
}
