package handlers

import (
	"net/http"
	"strconv"

	"laundr-go/internal/database"
	"laundr-go/internal/middleware"
	"laundr-go/internal/models"

	"github.com/gin-gonic/gin"
)

// GetReviews renders the public reviews page
func GetReviews(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	var reviews []models.Review
	database.DB.Preload("User").Preload("Transaction.Service").
		Order("created_at DESC").
		Find(&reviews)

	// Get eligible transactions (taken, not reviewed) for logged-in user
	var eligibleTransactions []models.Transaction
	if user != nil {
		database.DB.Preload("Service").
			Where("user_id = ? AND status = ?", user.ID, "taken").
			Where("id NOT IN (?)", database.DB.Model(&models.Review{}).Select("transaction_id")).
			Order("created_at DESC").
			Find(&eligibleTransactions)
	}

	data := BaseData(c, "Reviews - Laundr App", gin.H{
		"reviews":              reviews,
		"eligibleTransactions": eligibleTransactions,
	})
	c.HTML(http.StatusOK, "reviews.html", data)
}

// StoreReview creates a new review
func StoreReview(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	transactionIDStr := c.PostForm("transaction_id")
	ratingStr := c.PostForm("rating")
	comment := c.PostForm("comment")

	transactionID, _ := strconv.Atoi(transactionIDStr)
	rating, _ := strconv.Atoi(ratingStr)

	if rating < 1 || rating > 5 {
		c.Redirect(http.StatusFound, "/reviews?error=Rating+harus+1-5")
		return
	}

	// Check if already reviewed
	var existing models.Review
	if err := database.DB.Where("transaction_id = ?", transactionID).First(&existing).Error; err == nil {
		c.Redirect(http.StatusFound, "/reviews?error=Anda+sudah+memberikan+review")
		return
	}

	// Check ownership
	var transaction models.Transaction
	if err := database.DB.First(&transaction, transactionID).Error; err != nil {
		c.Redirect(http.StatusFound, "/reviews?error=Pesanan+tidak+ditemukan")
		return
	}

	if transaction.UserID == nil || *transaction.UserID != user.ID {
		c.Redirect(http.StatusFound, "/reviews?error=Anda+tidak+memiliki+akses")
		return
	}

	review := models.Review{
		TransactionID: uint(transactionID),
		UserID:        user.ID,
		Rating:        rating,
		Comment:       comment,
	}

	database.DB.Create(&review)
	c.Redirect(http.StatusFound, "/reviews?success=Terima+kasih+atas+review+Anda!+⭐")
}
