package model

import "time"

type Coupon struct {
	ID            int64     `json:"id"`
	Code          string    `json:"code"`
	Discount      float64   `json:"discount"`
	Active        bool      `json:"active"`
	Description   string    `json:"description"`
	CouponType    string    `json:"coupon_type"`
	DiscountType  string    `json:"discount_type"`
	DiscountValue float64   `json:"discount_value"`
	MinOrder      float64   `json:"min_order"`
	MaxDiscount   float64   `json:"max_discount"`
	StartDate     time.Time `json:"start_date"`
	EndDate       time.Time `json:"end_date"`
	Used          int       `json:"used"`
	CreatedAt     time.Time `json:"created_at"`
	CreatedBy     int64     `json:"created_by"`
	UpdatedAt     time.Time `json:"updated_at"`
	UpdatedBy     int64     `json:"updated_by"`
}
