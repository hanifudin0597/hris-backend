package service

import (
	"context"

	"hris-backend/internal/domain/entity"
	"hris-backend/internal/domain/repository"
)

// NotificationService handles notification business logic
type NotificationService struct {
	repo repository.NotificationRepository
}

// NewNotificationService creates a new notification service
func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// Create creates a new notification
func (s *NotificationService) Create(ctx context.Context, notif *entity.Notification) error {
	return s.repo.Create(ctx, notif)
}

// GetByUser retrieves notifications for a user
func (s *NotificationService) GetByUser(ctx context.Context, userID int64, page, limit int, unreadOnly bool) ([]entity.Notification, int64, error) {
	return s.repo.FindByUser(ctx, userID, page, limit, unreadOnly)
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(ctx context.Context, id int64) error {
	return s.repo.MarkAsRead(ctx, id)
}

// MarkAllAsRead marks all notifications as read for a user
func (s *NotificationService) MarkAllAsRead(ctx context.Context, userID int64) error {
	return s.repo.MarkAllAsRead(ctx, userID)
}

// Delete deletes a notification
func (s *NotificationService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// CountUnread returns the count of unread notifications
func (s *NotificationService) CountUnread(ctx context.Context, userID int64) (int64, error) {
	return s.repo.CountUnread(ctx, userID)
}
