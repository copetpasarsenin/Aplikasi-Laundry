package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"laundr-go/internal/database"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// AdminDashboard renders the admin dashboard
func AdminDashboard(c *gin.Context) {
	// Statistics
	var totalTransactions int64
	database.DB.Model(&models.Transaction{}).Where("status != ?", "cancelled").Count(&totalTransactions)

	var income float64
	database.DB.Model(&models.Transaction{}).Where("payment_status = ?", "2").Select("COALESCE(SUM(total_price), 0)").Scan(&income)

	var pendingOrders int64
	database.DB.Model(&models.Transaction{}).Where("status = ? AND payment_status != ?", "pending", "3").Count(&pendingOrders)

	var totalCustomers int64
	database.DB.Model(&models.User{}).Where("role = ?", "user").Count(&totalCustomers)

	// Recent transactions
	var recentTransactions []models.Transaction
	database.DB.Preload("User").Preload("Service").
		Where("status != ?", "cancelled").
		Order("created_at DESC").
		Find(&recentTransactions)

	data := BaseData(c, "Admin Dashboard - Laundr App", gin.H{
		"totalTransactions":  totalTransactions,
		"income":             income,
		"pendingOrders":      pendingOrders,
		"totalCustomers":     totalCustomers,
		"recentTransactions": recentTransactions,
	})
	c.HTML(http.StatusOK, "admin_index.html", data)
}

// UpdateOrderStatus updates the order status (pending -> process -> done -> taken)
func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	status := c.PostForm("status")

	validStatuses := map[string]bool{"pending": true, "process": true, "done": true, "taken": true}
	if !validStatuses[status] {
		c.Redirect(http.StatusFound, "/admin?error=Status+tidak+valid")
		return
	}

	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin?error=Transaksi+tidak+ditemukan")
		return
	}

	database.DB.Model(&transaction).Update("status", status)

	// Send notification
	if transaction.UserID != nil {
		statusMessages := map[string][2]string{
			"pending": {"⏳ Pesanan Menunggu", "Pesanan Anda sedang menunggu diproses"},
			"process": {"🧼 Sedang Dicuci", "Cucian Anda sedang dalam proses pencucian"},
			"done":    {"✅ Selesai", "Cucian Anda sudah selesai! Silakan diambil"},
			"taken":   {"👋 Sudah Diambil", "Cucian sudah diambil. Terima kasih!"},
		}

		if msg, ok := statusMessages[status]; ok {
			notif := models.Notification{
				UserID:  *transaction.UserID,
				Title:   msg[0],
				Message: msg[1],
			}
			database.DB.Create(&notif)
		}
	}

	c.Redirect(http.StatusFound, "/admin?success=Status+berhasil+diperbarui!")
}

// UpdatePaymentStatus updates the payment status (for cash payments)
func UpdatePaymentStatus(c *gin.Context) {
	id := c.Param("id")
	paymentStatus := c.PostForm("payment_status")

	if paymentStatus != "1" && paymentStatus != "2" {
		c.Redirect(http.StatusFound, "/admin?error=Status+pembayaran+tidak+valid")
		return
	}

	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin?error=Transaksi+tidak+ditemukan")
		return
	}

	database.DB.Model(&transaction).Update("payment_status", paymentStatus)

	// Notify if paid
	if paymentStatus == "2" && transaction.UserID != nil {
		notif := models.Notification{
			UserID:  *transaction.UserID,
			Title:   "💰 Pembayaran Diterima",
			Message: "Pembayaran tunai Anda telah dikonfirmasi oleh Admin.",
		}
		database.DB.Create(&notif)
	}

	c.Redirect(http.StatusFound, "/admin?success=Status+pembayaran+berhasil+diperbarui!")
}

// ExportReport exports financial report as Excel (.xlsx)
func ExportReport(c *gin.Context) {
	var transactions []models.Transaction
	database.DB.Preload("Service").
		Where("payment_status = ?", "2").
		Order("created_at DESC").
		Find(&transactions)

	f := excelize.NewFile()
	sheet := "Laporan Keuangan"
	f.SetSheetName("Sheet1", sheet)

	// Headers
	headers := []string{"No", "Tanggal", "Nama Pelanggan", "No. HP", "Layanan", "Qty", "Total", "Metode Bayar", "Status"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet, cell, h)
	}

	// Style header
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"4472C4"}},
	})
	f.SetCellStyle(sheet, "A1", fmt.Sprintf("%c1", 'A'+len(headers)-1), style)

	// Data
	for i, tx := range transactions {
		row := i + 2
		serviceName := ""
		if tx.Service != nil {
			serviceName = tx.Service.Name
		}
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), tx.CreatedAt.Format("02/01/2006"))
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), tx.CustomerName)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), tx.CustomerPhone)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), serviceName)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), tx.Qty)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), tx.TotalPrice)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), tx.PaymentMethod)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), tx.Status)
	}

	// Auto width
	for i := range headers {
		col := fmt.Sprintf("%c", 'A'+i)
		f.SetColWidth(sheet, col, col, 18)
	}

	filename := fmt.Sprintf("Laporan-Keuangan-%s.xlsx", time.Now().Format("2006-01-02-15-04-05"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	if err := f.Write(c.Writer); err != nil {
		c.String(http.StatusInternalServerError, "Gagal membuat file Excel")
	}
}

// AdminVouchers renders the admin voucher management page
func AdminVouchers(c *gin.Context) {
	var vouchers []models.Voucher
	database.DB.Order("created_at DESC").Find(&vouchers)

	data := BaseData(c, "Kelola Voucher - Admin", gin.H{
		"vouchers": vouchers,
	})
	c.HTML(http.StatusOK, "admin_vouchers.html", data)
}

// CreateVoucher creates a new voucher
func CreateVoucher(c *gin.Context) {
	code := c.PostForm("code")
	discountType := c.PostForm("discount_type")
	discountValueStr := c.PostForm("discount_value")
	minOrderStr := c.PostForm("min_order")
	maxDiscountStr := c.PostForm("max_discount")
	quotaStr := c.PostForm("quota")
	validFrom := c.PostForm("valid_from")
	validUntil := c.PostForm("valid_until")

	// Parse values
	discountValue := parseFloat(discountValueStr)
	minOrder := parseFloat(minOrderStr)

	var maxDiscount *float64
	if maxDiscountStr != "" {
		v := parseFloat(maxDiscountStr)
		maxDiscount = &v
	}

	var quota *int
	if quotaStr != "" {
		v := parseInt(quotaStr)
		quota = &v
	}

	validFromTime, _ := time.Parse("2006-01-02", validFrom)
	validUntilTime, _ := time.Parse("2006-01-02", validUntil)

	voucher := models.Voucher{
		Code:          fmt.Sprintf("%s", strings.ToUpper(code)),
		DiscountType:  discountType,
		DiscountValue: discountValue,
		MinOrder:      minOrder,
		MaxDiscount:   maxDiscount,
		Quota:         quota,
		UsedCount:     0,
		ValidFrom:     validFromTime,
		ValidUntil:    validUntilTime,
		IsActive:      c.PostForm("is_active") == "on",
	}

	if err := database.DB.Create(&voucher).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/vouchers?error=Gagal+menambah+voucher")
		return
	}

	c.Redirect(http.StatusFound, "/admin/vouchers?success=Voucher+berhasil+ditambahkan!")
}

// UpdateVoucher updates an existing voucher
func UpdateVoucher(c *gin.Context) {
	id := c.Param("id")

	var voucher models.Voucher
	if err := database.DB.First(&voucher, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/vouchers?error=Voucher+tidak+ditemukan")
		return
	}

	discountValue := parseFloat(c.PostForm("discount_value"))
	minOrder := parseFloat(c.PostForm("min_order"))

	var maxDiscount *float64
	if v := c.PostForm("max_discount"); v != "" {
		f := parseFloat(v)
		maxDiscount = &f
	}

	var quota *int
	if v := c.PostForm("quota"); v != "" {
		i := parseInt(v)
		quota = &i
	}

	validFromTime, _ := time.Parse("2006-01-02", c.PostForm("valid_from"))
	validUntilTime, _ := time.Parse("2006-01-02", c.PostForm("valid_until"))

	database.DB.Model(&voucher).Updates(map[string]interface{}{
		"code":           strings.ToUpper(c.PostForm("code")),
		"discount_type":  c.PostForm("discount_type"),
		"discount_value": discountValue,
		"min_order":      minOrder,
		"max_discount":   maxDiscount,
		"quota":          quota,
		"valid_from":     validFromTime,
		"valid_until":    validUntilTime,
		"is_active":      c.PostForm("is_active") == "on",
	})

	c.Redirect(http.StatusFound, "/admin/vouchers?success=Voucher+berhasil+diperbarui!")
}

// DeleteVoucher deletes a voucher
func DeleteVoucher(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Voucher{}, id)
	c.Redirect(http.StatusFound, "/admin/vouchers?success=Voucher+berhasil+dihapus!")
}

// Helper functions
func parseFloat(s string) float64 {
	v, _ := fmt.Sscanf(s, "%f", new(float64))
	if v == 0 {
		return 0
	}
	f := new(float64)
	fmt.Sscanf(s, "%f", f)
	return *f
}

func parseInt(s string) int {
	v, _ := fmt.Sscanf(s, "%d", new(int))
	if v == 0 {
		return 0
	}
	i := new(int)
	fmt.Sscanf(s, "%d", i)
	return *i
}
