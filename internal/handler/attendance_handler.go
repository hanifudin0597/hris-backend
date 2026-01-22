package handler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"hris-backend/internal/config"
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AttendanceHandler handles attendance HTTP requests
type AttendanceHandler struct {
	service         *service.AttendanceService
	employeeService *service.EmployeeService
	config          *config.Config
}

// NewAttendanceHandler creates a new attendance handler
func NewAttendanceHandler(service *service.AttendanceService, employeeService *service.EmployeeService, cfg *config.Config) *AttendanceHandler {
	return &AttendanceHandler{
		service:         service,
		employeeService: employeeService,
		config:          cfg,
	}
}

// ClockInRequest represents clock in request body
type ClockInRequest struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Notes     string  `json:"notes"`
}

// ClockIn handles employee clock in
func (h *AttendanceHandler) ClockIn(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req ClockInRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Get employee ID from user
	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	attendance, err := h.service.ClockIn(c.Request.Context(), &service.ClockInInput{
		EmployeeID: emp.ID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Notes:      req.Notes,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Clock in successful", attendance)
}

// ClockOutRequest represents clock out request body
type ClockOutRequest struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Notes     string  `json:"notes"`
}

// ClockOut handles employee clock out
func (h *AttendanceHandler) ClockOut(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		utils.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req ClockOutRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	// Get employee ID from user
	emp, err := h.employeeService.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	attendance, err := h.service.ClockOut(c.Request.Context(), &service.ClockOutInput{
		EmployeeID: emp.ID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Notes:      req.Notes,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Clock out successful", attendance)
}

// GetByID retrieves an attendance by UUID
func (h *AttendanceHandler) GetByID(c *gin.Context) {
	uuid := c.Param("id")

	attendance, err := h.service.GetByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Attendance retrieved successfully", attendance)
}

// GetAll retrieves all attendances
func (h *AttendanceHandler) GetAll(c *gin.Context) {
	pagination := utils.NewPagination(c)
	employeeUUID := c.Query("employee_id")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// Resolve employee UUID to ID if provided
	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	attendances, total, err := h.service.GetAll(c.Request.Context(), pagination.Page, pagination.Limit, employeeID, status, startDate, endDate)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Attendances retrieved successfully", attendances, pagination.GetMeta())
}

// ManualEntryRequest represents manual attendance entry request body
type ManualEntryRequest struct {
	EmployeeID string `json:"employee_id" validate:"required"` // UUID
	Date       string `json:"date" validate:"required"`
	ClockIn    string `json:"clock_in" validate:"required"`
	ClockOut   string `json:"clock_out"`
	Status     string `json:"status" validate:"required"`
	Notes      string `json:"notes"`
}

// ManualEntry creates a manual attendance entry (admin/HR only)
func (h *AttendanceHandler) ManualEntry(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req ManualEntryRequest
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

	attendance, err := h.service.ManualEntry(c.Request.Context(), &service.ManualAttendanceInput{
		EmployeeID: emp.ID,
		Date:       req.Date,
		ClockIn:    req.ClockIn,
		ClockOut:   req.ClockOut,
		Status:     req.Status,
		Notes:      req.Notes,
		ApprovedBy: userID,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Manual attendance created successfully", attendance)
}

// GetSummary returns attendance summary
func (h *AttendanceHandler) GetSummary(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	summary, err := h.service.GetSummary(c.Request.Context(), startDate, endDate)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Attendance summary retrieved successfully", summary)
}

// Export exports attendances
func (h *AttendanceHandler) Export(c *gin.Context) {
	employeeUUID := c.Query("employee_id")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// Resolve employee UUID to ID if provided
	var employeeID int64
	if employeeUUID != "" {
		emp, err := h.employeeService.GetByUUID(c.Request.Context(), employeeUUID)
		if err == nil {
			employeeID = emp.ID
		}
	}

	attendances, _, err := h.service.GetAll(c.Request.Context(), 1, 10000, employeeID, status, startDate, endDate)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Attendances exported successfully", attendances)
}

// UploadPhoto handles photo upload for clock in/out
func (h *AttendanceHandler) UploadPhoto(c *gin.Context) {
	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		utils.BadRequestResponse(c, "Photo is required", nil)
		return
	}
	defer file.Close()

	// Validate file size
	if header.Size > h.config.Upload.MaxSize {
		utils.BadRequestResponse(c, "File size exceeds maximum allowed", nil)
		return
	}

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	// Create attendance photos directory
	uploadPath := filepath.Join(h.config.Upload.Dir, "attendance")
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to create upload directory")
		return
	}

	// Save file
	filePath := filepath.Join(uploadPath, filename)
	dst, err := os.Create(filePath)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to save file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to save file")
		return
	}

	fileURL := fmt.Sprintf("/uploads/attendance/%s", filename)
	utils.SuccessResponse(c, "Photo uploaded successfully", gin.H{"url": fileURL})
}
