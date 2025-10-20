package models

import "time"

type Loan struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserName           string     `gorm:"type:varchar(50);not null" json:"user_name"`
	UserID             string     `gorm:"type:varchar(50);not null" json:"user_id"` // MongoDB _id
	LoanAmount         float64    `gorm:"type:decimal(12,2);not null" json:"loan_amount"`
	RepaymentTerm      int        `gorm:"not null" json:"repayment_term"` // in months
	TypeOfLoan         string     `gorm:"type:varchar(50);not null" json:"type_of_loan"`
	InterestRate       float64    `gorm:"type:decimal(5,2);not null" json:"interest_rate"`
	Purpose            string     `gorm:"type:text" json:"purpose"`
	Status             string     `gorm:"type:varchar(20);default:'pending'" json:"status"` // pending, approved, rejected, closed
	ApprovalDate       *time.Time `json:"approval_date"`                                    // pointer allows null
	ApprovedBy         string     `gorm:"type:varchar(50)" json:"approved_by"`              // MongoDB admin _id
	EMIAmount          float64    `gorm:"type:decimal(10,2)" json:"emi_amount"`
	RemainingPrincipal float64    `gorm:"type:decimal(12,2);default:0" json:"remaining_principal"`
	Reason             string     `gorm:"type:text;" json:"reason"`
	CreatedAt          time.Time  `gorm:"autoCreateTime"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime"`

	// Relationships
	EMIs []EMI `gorm:"foreignKey:LoanID" json:"emis"`
}
