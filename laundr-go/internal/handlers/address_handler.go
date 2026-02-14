package handlers

import (
	"net/http"
	"strings"

	"laundr-go/internal/database"
	"laundr-go/internal/middleware"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
)

// GetAddresses renders the address management page
func GetAddresses(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	var addresses []models.UserAddress
	database.DB.Where("user_id = ?", user.ID).Order("created_at DESC").Find(&addresses)

	data := BaseData(c, "Alamat Saya - Laundr App", gin.H{
		"addresses": addresses,
	})
	c.HTML(http.StatusOK, "addresses.html", data)
}

// StoreAddress creates a new address
func StoreAddress(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	label := strings.TrimSpace(c.PostForm("label"))
	recipient := strings.TrimSpace(c.PostForm("recipient"))
	phone := strings.TrimSpace(c.PostForm("phone"))
	address := strings.TrimSpace(c.PostForm("address"))

	if label == "" || recipient == "" || phone == "" || address == "" {
		c.Redirect(http.StatusFound, "/profile/addresses?error=Semua+field+harus+diisi")
		return
	}

	// Check if first address
	var count int64
	database.DB.Model(&models.UserAddress{}).Where("user_id = ?", user.ID).Count(&count)

	newAddress := models.UserAddress{
		UserID:    user.ID,
		Label:     label,
		Recipient: recipient,
		Phone:     phone,
		Address:   address,
		IsDefault: count == 0, // First address becomes default
	}

	database.DB.Create(&newAddress)
	c.Redirect(http.StatusFound, "/profile/addresses?success=Alamat+berhasil+ditambahkan!")
}

// UpdateAddress updates an existing address
func UpdateAddress(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")

	var addr models.UserAddress
	if err := database.DB.Where("user_id = ? AND id = ?", user.ID, id).First(&addr).Error; err != nil {
		c.Redirect(http.StatusFound, "/profile/addresses?error=Alamat+tidak+ditemukan")
		return
	}

	database.DB.Model(&addr).Updates(map[string]interface{}{
		"label":     c.PostForm("label"),
		"recipient": c.PostForm("recipient"),
		"phone":     c.PostForm("phone"),
		"address":   c.PostForm("address"),
	})

	c.Redirect(http.StatusFound, "/profile/addresses?success=Alamat+berhasil+diperbarui!")
}

// DeleteAddress deletes an address
func DeleteAddress(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")

	var addr models.UserAddress
	if err := database.DB.Where("user_id = ? AND id = ?", user.ID, id).First(&addr).Error; err != nil {
		c.Redirect(http.StatusFound, "/profile/addresses?error=Alamat+tidak+ditemukan")
		return
	}

	wasDefault := addr.IsDefault
	database.DB.Delete(&addr)

	// If deleted address was default, set first remaining as default
	if wasDefault {
		var firstAddr models.UserAddress
		if err := database.DB.Where("user_id = ?", user.ID).First(&firstAddr).Error; err == nil {
			database.DB.Model(&firstAddr).Update("is_default", true)
		}
	}

	c.Redirect(http.StatusFound, "/profile/addresses?success=Alamat+berhasil+dihapus!")
}

// SetDefaultAddress sets an address as the default
func SetDefaultAddress(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")

	// Reset all to non-default
	database.DB.Model(&models.UserAddress{}).Where("user_id = ?", user.ID).Update("is_default", false)

	// Set the selected one as default
	database.DB.Model(&models.UserAddress{}).Where("user_id = ? AND id = ?", user.ID, id).Update("is_default", true)

	c.Redirect(http.StatusFound, "/profile/addresses?success=Alamat+utama+berhasil+diubah!")
}
