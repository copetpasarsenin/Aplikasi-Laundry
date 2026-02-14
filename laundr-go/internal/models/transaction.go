package models

import (
	"encoding/json"
	"time"
)

type Transaction struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	CustomerName    string     `gorm:"size:255;not null" json:"customer_name"`
	CustomerPhone   string     `gorm:"size:50;not null" json:"customer_phone"`
	ServiceID       uint       `json:"service_id"`
	UserID          *uint      `json:"user_id"`
	Qty             int        `gorm:"not null" json:"qty"`
	TotalPrice      float64    `gorm:"not null" json:"total_price"`
	Type            string     `gorm:"size:50;not null" json:"type"`         // dropoff, pickup_delivery
	Address         string     `gorm:"type:text" json:"address"`
	Status          string     `gorm:"size:50;default:pending" json:"status"` // pending, process, done, taken, cancelled
	PaymentMethod   string     `gorm:"size:50;default:epayment" json:"payment_method"` // epayment, cash
	SnapToken       string     `gorm:"size:255" json:"snap_token"`
	PaymentStatus   string     `gorm:"size:10;default:1" json:"payment_status"` // 1: Belum Bayar, 2: Lunas, 3: Expired/Cancelled
	ItemsData       string     `gorm:"type:text" json:"items_data"`
	EstimatedDoneAt *time.Time `json:"estimated_done_at"`
	VoucherCode     string     `gorm:"size:50" json:"voucher_code"`
	DiscountAmount  float64    `gorm:"default:0" json:"discount_amount"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Relationships
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Service *Service `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
	Review  *Review  `gorm:"foreignKey:TransactionID" json:"review,omitempty"`
}

// ItemDetail represents a single item in the transaction
type ItemDetail struct {
	ServiceID   uint    `json:"service_id"`
	ServiceName string  `json:"service_name"`
	Price       float64 `json:"price"`
	Qty         int     `json:"qty"`
	Subtotal    float64 `json:"subtotal"`
}

// GetItemsData parses the JSON items_data field
func (t *Transaction) GetItemsData() ([]ItemDetail, error) {
	var items []ItemDetail
	if t.ItemsData == "" {
		return items, nil
	}
	err := json.Unmarshal([]byte(t.ItemsData), &items)
	return items, err
}

// SetItemsData serializes item details to JSON
func (t *Transaction) SetItemsData(items []ItemDetail) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	t.ItemsData = string(data)
	return nil
}

// GetPaymentStatusText returns human-readable payment status
func (t *Transaction) GetPaymentStatusText() string {
	switch t.PaymentStatus {
	case "1":
		return "Belum Bayar"
	case "2":
		return "Lunas"
	case "3":
		return "Expired/Batal"
	default:
		return "Unknown"
	}
}
