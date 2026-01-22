package handler

import (
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// DepartmentHandler handles department HTTP requests
type DepartmentHandler struct {
	service *service.DepartmentService
}

// NewDepartmentHandler creates a new department handler
func NewDepartmentHandler(service *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{service: service}
}

// CreateDepartmentRequest represents create department request body
type CreateDepartmentRequest struct {
	Name        string  `json:"name" validate:"required"`
	Code        string  `json:"code" validate:"required"`
	ParentID    *string `json:"parent_id"`  // UUID of parent department
	ManagerID   *string `json:"manager_id"` // UUID of manager employee
	Description string  `json:"description"`
}

// Create creates a new department
func (h *DepartmentHandler) Create(c *gin.Context) {
	var req CreateDepartmentRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	dept, err := h.service.Create(c.Request.Context(), &service.CreateDepartmentInput{
		Name:        req.Name,
		Code:        req.Code,
		ParentUUID:  req.ParentID,
		ManagerUUID: req.ManagerID,
		Description: req.Description,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Department created successfully", dept)
}

// GetByID retrieves a department by UUID
func (h *DepartmentHandler) GetByID(c *gin.Context) {
	uuid := c.Param("id")

	dept, err := h.service.GetByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Department retrieved successfully", dept)
}

// GetAll retrieves all departments
func (h *DepartmentHandler) GetAll(c *gin.Context) {
	pagination := utils.NewPagination(c)
	search := c.Query("search")

	departments, total, err := h.service.GetAll(c.Request.Context(), pagination.Page, pagination.Limit, search)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Departments retrieved successfully", departments, pagination.GetMeta())
}

// UpdateDepartmentRequest represents update department request body
type UpdateDepartmentRequest struct {
	Name        string  `json:"name" validate:"required"`
	Code        string  `json:"code" validate:"required"`
	ParentID    *string `json:"parent_id"`
	ManagerID   *string `json:"manager_id"`
	Description string  `json:"description"`
	IsActive    bool    `json:"is_active"`
}

// Update updates a department by UUID
func (h *DepartmentHandler) Update(c *gin.Context) {
	uuid := c.Param("id")

	var req UpdateDepartmentRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	dept, err := h.service.Update(c.Request.Context(), uuid, &service.UpdateDepartmentInput{
		Name:        req.Name,
		Code:        req.Code,
		ParentUUID:  req.ParentID,
		ManagerUUID: req.ManagerID,
		Description: req.Description,
		IsActive:    req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Department updated successfully", dept)
}

// Delete deletes a department by UUID
func (h *DepartmentHandler) Delete(c *gin.Context) {
	uuid := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), uuid); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Department deleted successfully", nil)
}
