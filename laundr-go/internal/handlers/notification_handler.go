package handlers

import (
	"net/http"
	"time"

	"laundr-go/internal/database"
	"laundr-go/internal/middleware"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
)

// MarkNotificationAsRead marks a single notification as read
func MarkNotificationAsRead(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")

	now := time.Now()
	database.DB.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", id, user.ID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		})

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// MarkAllNotificationsRead marks all notifications as read
func MarkAllNotificationsRead(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	now := time.Now()
	database.DB.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = ?", user.ID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		})

	c.Redirect(http.StatusFound, "/dashboard?success=Semua+notifikasi+sudah+dibaca")
}
