package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"laundr-go/internal/database"
	"laundr-go/internal/middleware"
	"laundr-go/internal/models"
	"laundr-go/internal/services"

	"github.com/gin-gonic/gin"
)

// GetHome renders the main landing page with services
func GetHome(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	if user != nil && user.IsAdmin() {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	var servicesList []models.Service
	database.DB.Find(&servicesList)

	// Active vouchers for promo banner
	var activeVouchers []models.Voucher
	database.DB.Where("is_active = ? AND valid_from <= NOW() AND valid_until >= NOW()", true).
		Where("quota IS NULL OR used_count < quota").
		Limit(2).
		Find(&activeVouchers)

	// Recent reviews for testimonial section
	var reviews []models.Review
	database.DB.Preload("User").Order("created_at DESC").Limit(3).Find(&reviews)

	data := BaseData(c, "Laundr App - Premium Laundry Service", gin.H{
		"services":       servicesList,
		"activeVouchers": activeVouchers,
		"reviews":        reviews,
	})

	c.HTML(http.StatusOK, "home.html", data)
}

// CreateOrder handles new order creation
func CreateOrder(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	itemsJSON := c.PostForm("items_json")
	var items []struct {
		ServiceID uint `json:"service_id"`
		Qty       int  `json:"qty"`
	}

	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil || len(items) == 0 {
		c.Redirect(http.StatusFound, "/?error=Pilih+minimal+1+layanan!")
		return
	}

	customerName := c.PostForm("customer_name")
	customerPhone := c.PostForm("customer_phone")
	orderType := c.PostForm("type")
	address := c.PostForm("address")
	paymentMethod := c.PostForm("payment_method")

	if customerName == "" || customerPhone == "" || orderType == "" {
		c.Redirect(http.StatusFound, "/?error=Data+tidak+lengkap!")
		return
	}

	if orderType == "pickup_delivery" && address == "" {
		c.Redirect(http.StatusFound, "/?error=Alamat+harus+diisi!")
		return
	}

	if paymentMethod == "" {
		paymentMethod = "epayment"
	}

	var grandTotal float64
	var itemsData []models.ItemDetail
	var totalQty int
	var firstServiceID uint

	for _, item := range items {
		var service models.Service
		if err := database.DB.First(&service, item.ServiceID).Error; err != nil {
			continue
		}
		subtotal := service.Price * float64(item.Qty)
		grandTotal += subtotal
		totalQty += item.Qty
		if firstServiceID == 0 {
			firstServiceID = service.ID
		}
		itemsData = append(itemsData, models.ItemDetail{
			ServiceID:   service.ID,
			ServiceName: service.Name,
			Price:       service.Price,
			Qty:         item.Qty,
			Subtotal:    subtotal,
		})
	}

	var voucherCode string
	var discountAmount float64

	voucherInput := c.PostForm("voucher_code")
	if voucherInput != "" {
		var voucher models.Voucher
		if err := database.DB.Where("code = ?", strings.ToUpper(voucherInput)).First(&voucher).Error; err == nil {
			check := voucher.IsValid(grandTotal)
			if check.Valid {
				discountAmount = voucher.CalculateDiscount(grandTotal)
				grandTotal -= discountAmount
				voucherCode = voucher.Code
				database.DB.Model(&voucher).Update("used_count", voucher.UsedCount+1)
			}
		}
	}

	estimatedDone := time.Now().Add(24 * time.Hour)
	var userID *uint
	if user != nil {
		userID = &user.ID
	}

	itemsDataJSON, _ := json.Marshal(itemsData)

	transaction := models.Transaction{
		CustomerName:    customerName,
		CustomerPhone:   customerPhone,
		ServiceID:       firstServiceID,
		UserID:          userID,
		Qty:             totalQty,
		TotalPrice:      grandTotal,
		Type:            orderType,
		Address:         address,
		PaymentMethod:   paymentMethod,
		Status:          "pending",
		PaymentStatus:   "1",
		ItemsData:       string(itemsDataJSON),
		EstimatedDoneAt: &estimatedDone,
		VoucherCode:     voucherCode,
		DiscountAmount:  discountAmount,
	}

	if err := database.DB.Create(&transaction).Error; err != nil {
		log.Println("Error creating transaction:", err)
		c.Redirect(http.StatusFound, "/?error=Gagal+membuat+pesanan")
		return
	}

	if paymentMethod != "cash" {
		snapToken, err := services.CreateSnapToken(&transaction, itemsData, discountAmount, voucherCode)
		if err != nil {
			log.Println("Midtrans Error:", err)
		} else {
			database.DB.Model(&transaction).Update("snap_token", snapToken)
		}
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/tracking?id=%d", transaction.ID))
}

// GetTracking renders the tracking page
func GetTracking(c *gin.Context) {
	var transaction *models.Transaction
	idStr := c.Query("id")
	if idStr != "" {
		var tx models.Transaction
		if err := database.DB.Preload("Service").Preload("Review").First(&tx, idStr).Error; err == nil {
			transaction = &tx
		}
	}

	data := BaseData(c, "Tracking Pesanan - Laundr App", gin.H{
		"transaction": transaction,
	})
	c.HTML(http.StatusOK, "tracking.html", data)
}

// CancelOrder cancels a pending order
func CancelOrder(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/tracking")
		return
	}
	if transaction.Status != "pending" {
		c.Redirect(http.StatusFound, fmt.Sprintf("/tracking?id=%s", id))
		return
	}
	database.DB.Model(&transaction).Updates(map[string]interface{}{
		"status": "cancelled", "payment_status": "3",
	})
	c.Redirect(http.StatusFound, fmt.Sprintf("/tracking?id=%s", id))
}

// DownloadInvoice generates an invoice page
func DownloadInvoice(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction
	if err := database.DB.Preload("Service").First(&transaction, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/tracking")
		return
	}
	if transaction.PaymentStatus != "2" {
		c.Redirect(http.StatusFound, fmt.Sprintf("/tracking?id=%s", id))
		return
	}
	itemsData, _ := transaction.GetItemsData()
	c.HTML(http.StatusOK, "invoice.html", gin.H{
		"transaction": transaction,
		"items":       itemsData,
	})
}

// MidtransCallback handles the Midtrans notification webhook
func MidtransCallback(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	orderID, _ := payload["order_id"].(string)
	statusCode, _ := payload["status_code"].(string)
	grossAmount, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)
	transactionStatus, _ := payload["transaction_status"].(string)

	if !services.VerifySignature(orderID, statusCode, grossAmount, signatureKey) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Invalid signature"})
		return
	}

	parts := strings.Split(orderID, "-")
	if len(parts) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}
	txID, _ := strconv.Atoi(parts[1])

	var transaction models.Transaction
	if err := database.DB.First(&transaction, txID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	switch transactionStatus {
	case "capture", "settlement":
		database.DB.Model(&transaction).Update("payment_status", "2")
		if transaction.UserID != nil {
			database.DB.Create(&models.Notification{
				UserID: *transaction.UserID, Title: "💰 Pembayaran Berhasil",
				Message: "Pembayaran Anda telah kami terima.",
			})
		}
	case "expire", "cancel", "deny":
		database.DB.Model(&transaction).Updates(map[string]interface{}{
			"payment_status": "3", "status": "cancelled",
		})
	}

	c.JSON(http.StatusOK, gin.H{"message": "OK"})
}

// MarkAsPaid marks an order as paid
func MarkAsPaid(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/tracking")
		return
	}
	if transaction.PaymentStatus == "1" {
		database.DB.Model(&transaction).Update("payment_status", "2")
		if transaction.UserID != nil {
			database.DB.Create(&models.Notification{
				UserID: *transaction.UserID, Title: "💰 Pembayaran Berhasil",
				Message: "Pembayaran Anda telah kami terima.",
			})
		}
	}
	c.Redirect(http.StatusFound, fmt.Sprintf("/tracking?id=%s", id))
}

// GetDashboard renders the user dashboard
func GetDashboard(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	if user.IsAdmin() {
		c.Redirect(http.StatusFound, "/admin")
		return
	}

	var transactions []models.Transaction
	database.DB.Preload("Service").Where("user_id = ?", user.ID).Order("created_at DESC").Find(&transactions)

	data := BaseData(c, "Dashboard - Laundr App", gin.H{
		"transactions": transactions,
	})
	c.HTML(http.StatusOK, "dashboard.html", data)
}
