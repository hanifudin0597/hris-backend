package handler

import (
	"hris-backend/internal/utils"
	apperrors "hris-backend/pkg/errors"

	"github.com/gin-gonic/gin"
)

// handleError handles AppError and sends appropriate response
func handleError(c *gin.Context, err error) {
	if appErr, ok := apperrors.As(err); ok {
		utils.ErrorResponse(c, appErr.Code, appErr.Message, nil)
		return
	}
	utils.InternalServerErrorResponse(c, "")
}
