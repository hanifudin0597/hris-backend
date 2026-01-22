package handler

import (
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// PositionHandler handles position HTTP requests
type PositionHandler struct {
	service *service.PositionService
}

// NewPositionHandler creates a new position handler
func NewPositionHandler(service *service.PositionService) *PositionHandler {
	return &PositionHandler{service: service}
}

// CreatePositionRequest represents create position request body
type CreatePositionRequest struct {
	Title        string  `json:"title" validate:"required"`
	Code         string  `json:"code" validate:"required"`
	Level        string  `json:"level"`
	DepartmentID *string `json:"department_id"` // UUID
	Description  string  `json:"description"`
}

// Create creates a new position
func (h *PositionHandler) Create(c *gin.Context) {
	var req CreatePositionRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	pos, err := h.service.Create(c.Request.Context(), &service.CreatePositionInput{
		Title:          req.Title,
		Code:           req.Code,
		Level:          req.Level,
		DepartmentUUID: req.DepartmentID,
		Description:    req.Description,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "Position created successfully", pos)
}

// GetByID retrieves a position by UUID
func (h *PositionHandler) GetByID(c *gin.Context) {
	uuid := c.Param("id")

	pos, err := h.service.GetByUUID(c.Request.Context(), uuid)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Position retrieved successfully", pos)
}

// GetAll retrieves all positions
func (h *PositionHandler) GetAll(c *gin.Context) {
	pagination := utils.NewPagination(c)
	search := c.Query("search")
	departmentUUID := c.Query("department_id")

	positions, total, err := h.service.GetAll(c.Request.Context(), pagination.Page, pagination.Limit, search, departmentUUID)
	if err != nil {
		handleError(c, err)
		return
	}

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Positions retrieved successfully", positions, pagination.GetMeta())
}

// UpdatePositionRequest represents update position request body
type UpdatePositionRequest struct {
	Title        string  `json:"title" validate:"required"`
	Code         string  `json:"code" validate:"required"`
	Level        string  `json:"level"`
	DepartmentID *string `json:"department_id"`
	Description  string  `json:"description"`
	IsActive     bool    `json:"is_active"`
}

// Update updates a position by UUID
func (h *PositionHandler) Update(c *gin.Context) {
	uuid := c.Param("id")

	var req UpdatePositionRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	pos, err := h.service.Update(c.Request.Context(), uuid, &service.UpdatePositionInput{
		Title:          req.Title,
		Code:           req.Code,
		Level:          req.Level,
		DepartmentUUID: req.DepartmentID,
		Description:    req.Description,
		IsActive:       req.IsActive,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Position updated successfully", pos)
}

// Delete deletes a position by UUID
func (h *PositionHandler) Delete(c *gin.Context) {
	uuid := c.Param("id")

	if err := h.service.Delete(c.Request.Context(), uuid); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Position deleted successfully", nil)
}
