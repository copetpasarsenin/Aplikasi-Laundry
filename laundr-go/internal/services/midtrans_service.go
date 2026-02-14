package services

import (
	"bytes"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"laundr-go/internal/config"
	"laundr-go/internal/models"
)

// MidtransItemDetail represents an item for Midtrans
type MidtransItemDetail struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
}

// MidtransSnapRequest is the payload for creating a Snap token
type MidtransSnapRequest struct {
	TransactionDetails struct {
		OrderID     string `json:"order_id"`
		GrossAmount int    `json:"gross_amount"`
	} `json:"transaction_details"`
	CustomerDetails struct {
		FirstName string `json:"first_name"`
		Phone     string `json:"phone"`
	} `json:"customer_details"`
	ItemDetails []MidtransItemDetail `json:"item_details"`
}

// MidtransSnapResponse is the response from Snap API
type MidtransSnapResponse struct {
	Token       string   `json:"token"`
	RedirectURL string   `json:"redirect_url"`
	ErrorMessages []string `json:"error_messages,omitempty"`
}

// CreateSnapToken creates a Midtrans Snap token for the transaction
func CreateSnapToken(transaction *models.Transaction, items []models.ItemDetail, discountAmount float64, voucherCode string) (string, error) {
	cfg := config.AppConfig

	var baseURL string
	if cfg.MidtransIsProduction {
		baseURL = "https://app.midtrans.com/snap/v1/transactions"
	} else {
		baseURL = "https://app.sandbox.midtrans.com/snap/v1/transactions"
	}

	// Build item details
	var itemDetails []MidtransItemDetail
	for _, item := range items {
		itemDetails = append(itemDetails, MidtransItemDetail{
			ID:       fmt.Sprintf("SVC-%d", item.ServiceID),
			Name:     item.ServiceName,
			Price:    int(item.Price),
			Quantity: item.Qty,
		})
	}

	// Add discount as negative item if applicable
	if discountAmount > 0 {
		itemDetails = append(itemDetails, MidtransItemDetail{
			ID:       "DISCOUNT",
			Name:     fmt.Sprintf("Diskon Voucher (%s)", voucherCode),
			Price:    int(-discountAmount),
			Quantity: 1,
		})
	}

	// Build request
	reqBody := MidtransSnapRequest{}
	reqBody.TransactionDetails.OrderID = fmt.Sprintf("TRX-%d-%d", transaction.ID, transaction.CreatedAt.Unix())
	reqBody.TransactionDetails.GrossAmount = int(transaction.TotalPrice)
	reqBody.CustomerDetails.FirstName = transaction.CustomerName
	reqBody.CustomerDetails.Phone = transaction.CustomerPhone
	reqBody.ItemDetails = itemDetails

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Make HTTP request
	req, err := http.NewRequest("POST", baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(cfg.MidtransServerKey, "")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Midtrans API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var snapResp MidtransSnapResponse
	if err := json.Unmarshal(body, &snapResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if snapResp.Token == "" {
		return "", fmt.Errorf("no token received: %v", snapResp.ErrorMessages)
	}

	return snapResp.Token, nil
}

// VerifySignature verifies the Midtrans callback signature
func VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	serverKey := config.AppConfig.MidtransServerKey
	raw := orderID + statusCode + grossAmount + serverKey
	hash := sha512.Sum512([]byte(raw))
	computed := fmt.Sprintf("%x", hash)
	return computed == signatureKey
}
