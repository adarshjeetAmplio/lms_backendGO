package models

import "time"

type Payment struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	EMIID         uint      `gorm:"not null" json:"emi_id"`
	AmountPaid    float64   `gorm:"type:decimal(10,2);not null" json:"amount_paid"`
	PaymentDate   time.Time `json:"payment_date"`
	PaymentMode   string    `gorm:"type:varchar(30)" json:"payment_mode"` // e.g., UPI, Bank Transfer
	TransactionID string    `gorm:"type:varchar(100)" json:"transaction_id"`
	Remarks       string    `gorm:"type:text" json:"remarks"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}
