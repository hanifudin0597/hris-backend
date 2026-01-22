package handler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"hris-backend/internal/config"
	"hris-backend/internal/domain/entity"
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EmployeeHandler handles employee HTTP requests
type EmployeeHandler struct {
	service *service.EmployeeService
	config  *config.Config
}

// NewEmployeeHandler creates a new employee handler
func NewEmployeeHandler(service *service.EmployeeService, cfg *config.Config) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		config:  cfg,
	}
}

// CreateEmployeeRequest represents create employee request body
type CreateEmployeeRequest struct {
	EmployeeNumber           string  `json:"employee_number" validate:"required"`
	FirstName                string  `json:"first_name" validate:"required"`
	LastName                 string  `json:"last_name" validate:"required"`
	Email                    string  `json:"email" validate:"required,email"`
	Phone                    string  `json:"phone"`
	DateOfBirth              *string `json:"date_of_birth"`
	Gender                   string  `json:"gender"`
	MaritalStatus            string  `json:"marital_status"`
	Address                  string  `json:"address"`
	City                     string  `json:"city"`
	Province                 string  `json:"province"`
	PostalCode               string  `json:"postal_code"`
	Country                  string  `json:"country"`
	DepartmentID             *string `json:"department_id"` // UUID
	PositionID               *string `json:"position_id"`   // UUID
	ManagerID                *string `json:"manager_id"`    // UUID
	EmploymentType           string  `json:"employment_type"`
	EmploymentStatus         string  `json:"employment_status"`
	JoinDate                 string  `json:"join_date" validate:"required"`
	EndDate                  *string `json:"end_date"`
	ProbationEndDate         *string `json:"probation_end_date"`
	BankName                 string  `json:"bank_name"`
	BankAccountNumber        string  `json:"bank_account_number"`
	BankAccountHolder        string  `json:"bank_account_holder"`
	EmergencyContactName     string  `json:"emergency_contact_name"`
	EmergencyContactPhone    string  `json:"emergency_contact_phone"`
	EmergencyContactRelation string  `json:"emergency_contact_relation"`
	CreateUserAccount        bool    `json:"create_user_account"`
}

// Create creates a new employee
func (h *EmployeeHandler) Create(c *gin.Context) {
	var req CreateEmployeeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	emp, err := h.service.Create(c.Request.Context(), &service.CreateEmployeeInput{
		EmployeeNumber:           req.EmployeeNumber,
		FirstName:                req.FirstName,
		LastName:                 req.LastName,
		Email:                    req.Email,
		Phone:                    req.Phone,
		DateOfBirth:              req.DateOfBirth,
		Gender:                   req.Gender,
		MaritalStatus:            req.MaritalStatus,
		Address:                  req.Address,
		City:                     req.City,
		Province:                 req.Province,
		PostalCode:               req.PostalCode,
		Country:                  req.Country,
		DepartmentUUID:           req.DepartmentID,
		PositionUUID:             req.PositionID,
		ManagerUUID:              req.ManagerID,
		EmploymentType:           req.EmploymentType,
		EmploymentStatus:         req.EmploymentStatus,
		JoinDate:                 req.JoinDate,
		EndDate:                  req.EndDate,
		ProbationEndDate:         req.ProbationEndDate,
		BankName:                 req.BankName,
		BankAccountNumber:        req.BankAccountNumber,
		BankAccountHolder:        req.BankAccountHolder,
		EmergencyContactName:     req.EmergencyContactName,
		EmergencyContactPhone:    req.EmergencyContactPhone,
		EmergencyContactRelation: req.EmergencyContactRelation,
		CreateUserAccount:        req.CreateUserAccount,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Employee created successfully", emp)
}

// GetByID retrieves an employee by UUID
func (h *EmployeeHandler) GetByID(c *gin.Context) {
	uuid := c.Param("id")

	emp, err := h.service.GetByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Employee retrieved successfully", emp)
}

// GetAll retrieves all employees
func (h *EmployeeHandler) GetAll(c *gin.Context) {
	pagination := utils.NewPagination(c)
	search := c.Query("search")
	departmentUUID := c.Query("department_id")
	status := c.Query("status")

	employees, total, err := h.service.GetAll(c.Request.Context(), pagination.Page, pagination.Limit, search, departmentUUID, status)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Employees retrieved successfully", employees, pagination.GetMeta())
}

// UpdateEmployeeRequest represents update employee request body
type UpdateEmployeeRequest struct {
	FirstName                string  `json:"first_name" validate:"required"`
	LastName                 string  `json:"last_name" validate:"required"`
	Phone                    string  `json:"phone"`
	DateOfBirth              *string `json:"date_of_birth"`
	Gender                   string  `json:"gender"`
	MaritalStatus            string  `json:"marital_status"`
	Address                  string  `json:"address"`
	City                     string  `json:"city"`
	Province                 string  `json:"province"`
	PostalCode               string  `json:"postal_code"`
	Country                  string  `json:"country"`
	DepartmentID             *string `json:"department_id"`
	PositionID               *string `json:"position_id"`
	ManagerID                *string `json:"manager_id"`
	EmploymentType           string  `json:"employment_type"`
	EmploymentStatus         string  `json:"employment_status"`
	EndDate                  *string `json:"end_date"`
	ProbationEndDate         *string `json:"probation_end_date"`
	BankName                 string  `json:"bank_name"`
	BankAccountNumber        string  `json:"bank_account_number"`
	BankAccountHolder        string  `json:"bank_account_holder"`
	EmergencyContactName     string  `json:"emergency_contact_name"`
	EmergencyContactPhone    string  `json:"emergency_contact_phone"`
	EmergencyContactRelation string  `json:"emergency_contact_relation"`
	IsActive                 bool    `json:"is_active"`
}

// Update updates an employee by UUID
func (h *EmployeeHandler) Update(c *gin.Context) {
	uuid := c.Param("id")
	userID := middleware.GetUserID(c)

	var req UpdateEmployeeRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	emp, err := h.service.Update(c.Request.Context(), uuid, &service.UpdateEmployeeInput{
		FirstName:                req.FirstName,
		LastName:                 req.LastName,
		Phone:                    req.Phone,
		DateOfBirth:              req.DateOfBirth,
		Gender:                   req.Gender,
		MaritalStatus:            req.MaritalStatus,
		Address:                  req.Address,
		City:                     req.City,
		Province:                 req.Province,
		PostalCode:               req.PostalCode,
		Country:                  req.Country,
		DepartmentUUID:           req.DepartmentID,
		PositionUUID:             req.PositionID,
		ManagerUUID:              req.ManagerID,
		EmploymentType:           req.EmploymentType,
		EmploymentStatus:         req.EmploymentStatus,
		EndDate:                  req.EndDate,
		ProbationEndDate:         req.ProbationEndDate,
		BankName:                 req.BankName,
		BankAccountNumber:        req.BankAccountNumber,
		BankAccountHolder:        req.BankAccountHolder,
		EmergencyContactName:     req.EmergencyContactName,
		EmergencyContactPhone:    req.EmergencyContactPhone,
		EmergencyContactRelation: req.EmergencyContactRelation,
		IsActive:                 req.IsActive,
	}, userID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Employee updated successfully", emp)
}

// Delete deletes an employee by UUID
func (h *EmployeeHandler) Delete(c *gin.Context) {
	uuid := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), uuid); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Employee deleted successfully", nil)
}

// UploadDocument uploads a document for an employee
func (h *EmployeeHandler) UploadDocument(c *gin.Context) {
	employeeUUID := c.Param("id")
	userID := middleware.GetUserID(c)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.BadRequestResponse(c, "File is required", nil)
		return
	}
	defer file.Close()

	documentType := c.PostForm("document_type")
	if documentType == "" {
		utils.BadRequestResponse(c, "Document type is required", nil)
		return
	}

	// Check file size
	if header.Size > h.config.Upload.MaxSize {
		utils.BadRequestResponse(c, "File size exceeds maximum allowed", nil)
		return
	}

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s_%s%s", employeeUUID, uuid.New().String(), ext)

	// Create employee directory
	uploadPath := filepath.Join(h.config.Upload.Dir, "employees", employeeUUID)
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

	// Create document record
	fileURL := fmt.Sprintf("/uploads/employees/%s/%s", employeeUUID, filename)
	doc := &entity.EmployeeDocument{
		DocumentType: documentType,
		DocumentName: header.Filename,
		FileURL:      fileURL,
		FileSize:     header.Size,
		UploadedBy:   &userID,
		UploadedAt:   time.Now(),
		ExpiryDate:   nil,
		Notes:        c.PostForm("notes"),
	}

	if err := h.service.UploadDocument(c.Request.Context(), employeeUUID, doc); err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Document uploaded successfully", doc)
}

// GetDocuments retrieves all documents for an employee by UUID
func (h *EmployeeHandler) GetDocuments(c *gin.Context) {
	employeeUUID := c.Param("id")

	docs, err := h.service.GetDocuments(c.Request.Context(), employeeUUID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Documents retrieved successfully", docs)
}

// GetHistory retrieves employment history for an employee by UUID
func (h *EmployeeHandler) GetHistory(c *gin.Context) {
	employeeUUID := c.Param("id")

	history, err := h.service.GetHistory(c.Request.Context(), employeeUUID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "History retrieved successfully", history)
}

// Export exports employees to CSV/Excel
func (h *EmployeeHandler) Export(c *gin.Context) {
	search := c.Query("search")
	departmentUUID := c.Query("department_id")
	status := c.Query("status")

	employees, _, err := h.service.GetAll(c.Request.Context(), 1, 10000, search, departmentUUID, status)
	if err != nil {
		handleError(c, err)
		return
	}

	// For now, return JSON. In production, you'd generate Excel/CSV
	utils.SuccessResponse(c, "Employees exported successfully", employees)
}
