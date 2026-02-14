package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminMiddleware checks if the authenticated user has admin role
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetCurrentUser(c)
		if user == nil || !user.IsAdmin() {
			c.HTML(http.StatusForbidden, "error.html", gin.H{
				"message": "Akses ditolak. Halaman ini khusus admin.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
