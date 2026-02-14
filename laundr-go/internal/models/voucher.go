package models

import (
	"math"
	"time"
)

type Voucher struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	Code          string     `gorm:"size:50;uniqueIndex;not null" json:"code"`
	DiscountType  string     `gorm:"size:20;not null" json:"discount_type"` // percent, fixed
	DiscountValue float64    `gorm:"not null" json:"discount_value"`
	MinOrder      float64    `gorm:"default:0" json:"min_order"`
	MaxDiscount   *float64   `json:"max_discount"`
	Quota         *int       `json:"quota"`
	UsedCount     int        `gorm:"default:0" json:"used_count"`
	ValidFrom     time.Time  `gorm:"type:date" json:"valid_from"`
	ValidUntil    time.Time  `gorm:"type:date" json:"valid_until"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// VoucherValidation represents the result of voucher validation
type VoucherValidation struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
}

// IsValid checks whether the voucher is valid for the given order total
func (v *Voucher) IsValid(orderTotal float64) VoucherValidation {
	now := time.Now()

	// Check active
	if !v.IsActive {
		return VoucherValidation{Valid: false, Message: "Voucher tidak aktif"}
	}

	// Check date validity
	validFrom := time.Date(v.ValidFrom.Year(), v.ValidFrom.Month(), v.ValidFrom.Day(), 0, 0, 0, 0, v.ValidFrom.Location())
	validUntil := time.Date(v.ValidUntil.Year(), v.ValidUntil.Month(), v.ValidUntil.Day(), 23, 59, 59, 0, v.ValidUntil.Location())

	if now.Before(validFrom) || now.After(validUntil) {
		return VoucherValidation{Valid: false, Message: "Voucher sudah expired atau belum berlaku"}
	}

	// Check quota
	if v.Quota != nil && v.UsedCount >= *v.Quota {
		return VoucherValidation{Valid: false, Message: "Kuota voucher sudah habis"}
	}

	// Check minimum order
	if v.MinOrder > 0 && orderTotal < v.MinOrder {
		return VoucherValidation{
			Valid:   false,
			Message: "Minimum order belum terpenuhi",
		}
	}

	return VoucherValidation{Valid: true, Message: "Voucher valid"}
}

// CalculateDiscount calculates the discount amount for the given order total
func (v *Voucher) CalculateDiscount(orderTotal float64) float64 {
	var discount float64

	if v.DiscountType == "percent" {
		discount = (v.DiscountValue / 100) * orderTotal
		// Apply max discount cap
		if v.MaxDiscount != nil && discount > *v.MaxDiscount {
			discount = *v.MaxDiscount
		}
	} else {
		discount = v.DiscountValue
	}

	// Discount can't exceed order total
	return math.Min(discount, orderTotal)
}
