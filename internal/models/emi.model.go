package models

import "time"

type EMI struct {
	ID                 uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LoanID             uint      `gorm:"not null" json:"loan_id"`
	MonthNo            int       `gorm:"not null" json:"month_no"`
	DueDate            time.Time `json:"due_date"`
	PrincipalComponent float64   `gorm:"type:decimal(10,2)" json:"principal_component"`
	InterestComponent  float64   `gorm:"type:decimal(10,2)" json:"interest_component"`
	TotalAmount        float64   `gorm:"type:decimal(10,2)" json:"total_amount"`
	Status             string    `gorm:"type:varchar(20);default:'unpaid'" json:"status"` // unpaid, paid, overdue
	PaidDate           *time.Time `json:"paid_date"`
	OverdueDays        int       `gorm:"default:0" json:"overdue_days"`
	PenaltyAmount      float64   `gorm:"type:decimal(10,2);default:0" json:"penalty_amount"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Payments []Payment `gorm:"foreignKey:EMIID" json:"payments"`
}
