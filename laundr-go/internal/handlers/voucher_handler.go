package handlers

import (
	"net/http"
	"strings"

	"laundr-go/internal/database"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
)

// GetVouchers renders the public voucher listing page
func GetVouchers(c *gin.Context) {

	var vouchers []models.Voucher
	database.DB.Where("is_active = ? AND valid_from <= NOW() AND valid_until >= NOW()", true).
		Where("quota IS NULL OR used_count < quota").
		Order("created_at DESC").
		Find(&vouchers)

	data := BaseData(c, "Voucher Tersedia - Laundr App", gin.H{
		"vouchers": vouchers,
	})
	c.HTML(http.StatusOK, "vouchers.html", data)
}

// CheckVoucher checks voucher validity (AJAX JSON response)
func CheckVoucher(c *gin.Context) {
	code := c.PostForm("code")
	totalStr := c.PostForm("total")

	if code == "" || totalStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"valid":   false,
			"message": "Kode voucher dan total harus diisi",
		})
		return
	}

	total := parseFloat(totalStr)

	var voucher models.Voucher
	if err := database.DB.Where("code = ?", strings.ToUpper(code)).First(&voucher).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"valid":   false,
			"message": "Kode voucher tidak ditemukan",
		})
		return
	}

	check := voucher.IsValid(total)
	if !check.Valid {
		c.JSON(http.StatusOK, gin.H{
			"valid":   false,
			"message": check.Message,
		})
		return
	}

	discount := voucher.CalculateDiscount(total)

	c.JSON(http.StatusOK, gin.H{
		"valid":          true,
		"message":        "Voucher berhasil digunakan!",
		"discount":       discount,
		"discount_type":  voucher.DiscountType,
		"discount_value": voucher.DiscountValue,
		"final_total":    total - discount,
	})
}
