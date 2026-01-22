package handler

import (
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// NotificationHandler handles notification HTTP requests
type NotificationHandler struct {
	service *service.NotificationService
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// GetAll retrieves all notifications for current user
func (h *NotificationHandler) GetAll(c *gin.Context) {
	userID := middleware.GetUserID(c)
	pagination := utils.NewPagination(c)
	unreadOnly := c.Query("unread_only") == "true"

	notifications, total, err := h.service.GetByUser(c.Request.Context(), userID, pagination.Page, pagination.Limit, unreadOnly)
	if err != nil {
		handleError(c, err)
		return
	}

	unreadCount, _ := h.service.CountUnread(c.Request.Context(), userID)

	pagination.SetTotal(total)
	utils.PaginatedResponse(c, "Notifications retrieved successfully", gin.H{
		"notifications": notifications,
		"unread_count":  unreadCount,
	}, pagination.GetMeta())
}

// MarkAsRead marks a notification as read (by UUID - needs to look up ID)
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	// For notification, the ID in path is a UUID but service expects int64
	// This needs a FindByUUID method in notification repo/service
	// For now, simulating by parsing as int64 if possible
	idParam := c.Param("id")

	// Try to parse as int64 directly (for backward compatibility)
	var id int64
	if _, err := utils.ParseInt64(idParam); err != nil {
		// ID is UUID - would need FindByUUID method
		utils.BadRequestResponse(c, "Invalid notification ID", nil)
		return
	}
	id, _ = utils.ParseInt64(idParam)

	if err := h.service.MarkAsRead(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Notification marked as read", nil)
}

// MarkAllAsRead marks all notifications as read
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := middleware.GetUserID(c)

	if err := h.service.MarkAllAsRead(c.Request.Context(), userID); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "All notifications marked as read", nil)
}

// Delete deletes a notification
func (h *NotificationHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")

	id, err := utils.ParseInt64(idParam)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid notification ID", nil)
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Notification deleted successfully", nil)
}
