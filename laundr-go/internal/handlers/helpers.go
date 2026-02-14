package handlers

import (
	"laundr-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

// BaseData returns common template data including user info for the navbar
func BaseData(c *gin.Context, title string, extra ...gin.H) gin.H {
	data := gin.H{
		"title": title,
	}

	user := middleware.GetCurrentUser(c)
	if user != nil {
		data["user"] = true
		data["userName"] = user.Name
		data["isAdmin"] = user.IsAdmin()
		data["userID"] = user.ID
	}

	// Merge extra data
	for _, e := range extra {
		for k, v := range e {
			data[k] = v
		}
	}

	return data
}
