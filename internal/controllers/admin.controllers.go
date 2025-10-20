package controllers

import (
	"math"
	"net/http"
	"time"

	"github.com/adarshjeetAmplio/lms_backendGO/internal/config"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/models"
	"github.com/gin-gonic/gin"
)

// Borrower requests a new loan

// Admin views all loan requests
func GetAllLoans(c *gin.Context) {
	var loans []models.Loan

	if err := config.DB.Preload("EMIs").Order("created_at desc").Find(&loans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch loans"})
		return
	}

	c.JSON(http.StatusOK, loans)
}


// Admin approves or rejects a loan
// func UpdateLoanStatus(c *gin.Context) {
// 	id := c.Param("id")

// 	var body struct {
// 		Status     string  `json:"status"`      // approved / rejected
// 		ApprovedBy string  `json:"approved_by"` // admin MongoDB ID
// 		EMIAmount  float64 `json:"emi_amount"`
// 	}
// 	if err := c.ShouldBindJSON(&body); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	var loan models.Loan
// 	if err := config.DB.First(&loan, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Loan not found"})
// 		return
// 	}

// 	if body.Status != "approved" && body.Status != "rejected" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
// 		return
// 	}

// 	now := time.Now()
// 	loan.Status = body.Status
// 	loan.ApprovalDate = &now
// 	loan.ApprovedBy = body.ApprovedBy

// 	if body.Status == "approved" {
// 		loan.EMIAmount = body.EMIAmount
// 	}

// 	if err := config.DB.Save(&loan).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update loan status"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Loan status updated", "loan": loan})
// }


// --- helper function to generate EMI schedule ---
func GenerateEMISchedule(loan *models.Loan) ([]models.EMI, error) {
	P := loan.LoanAmount
	R := loan.InterestRate / 12 / 100
	N := float64(loan.RepaymentTerm)

	// EMI calculation
	emi := P * R * math.Pow(1+R, N) / (math.Pow(1+R, N) - 1)
	emi = math.Round(emi*100) / 100 // round to 2 decimals

	var schedule []models.EMI
	remaining := P
	startDate := time.Now().AddDate(0, 1, 0) // first EMI after 1 month

	for i := 1; i <= int(N); i++ {
		interest := remaining * R
		principal := emi - interest
		remaining -= principal

		// round to 2 decimals
		interest = math.Round(interest*100) / 100
		principal = math.Round(principal*100) / 100
		remaining = math.Round(remaining*100) / 100

		emiEntry := models.EMI{
			LoanID:             loan.ID,
			MonthNo:            i,
			DueDate:            startDate.AddDate(0, i-1, 0),
			PrincipalComponent: principal,
			InterestComponent:  interest,
			TotalAmount:        emi,
			Status:             "unpaid",
		}
		schedule = append(schedule, emiEntry)
	}

	return schedule, nil
}

// --- main controller: admin approves/rejects ---
// func UpdateLoanStatus(c *gin.Context) {
// 	id := c.Param("id")

// 	var body struct {
// 		Status     string `json:"status"`      // approved / rejected
// 		ApprovedBy string `json:"approved_by"` // admin MongoDB ID
// 		Reason     string `json:"reason"`
// 	}
// 	if err := c.ShouldBindJSON(&body); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	var loan models.Loan
// 	if err := config.DB.First(&loan, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Loan not found"})
// 		return
// 	}

// 	if body.Status != "approved" && body.Status != "rejected" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
// 		return
// 	}

// 	userIDInterface, exists := c.Get("id")
// 	if !exists {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
// 		return
// 	}

// 	// Convert to correct type if necessary
// 	roleInterface, exists :=c.Get("role")
// 	if !exists {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error":"Your role is not found in context"})
// 		return;
// 	}

// 	approverRole, ok := roleInterface.(string)
// 	if !ok || roleInterface != "admin"{
// 		c.JSON(http.StatusUnauthorized, gin.H({"error":"You are not authorized to process the loan request"}))
// 		return;
// 	}

// 	ApproverID, ok := userIDInterface.(string) // or uint, depends on how you stored it in the token
// 	if !ok {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
// 		return
// 	}

// 	now := time.Now()
// 	loan.Status = body.Status
// 	loan.Reason = body.Reason
// 	loan.ApprovalDate = &now
// 	loan.ApprovedBy = ApproverID

// 	if body.Status == "approved" {
// 		// Generate EMI schedule automatically
// 		schedule, _ := GenerateEMISchedule(&loan)

// 		if len(schedule) > 0 {
// 			loan.EMIAmount = schedule[0].TotalAmount
// 			loan.RemainingPrincipal = loan.LoanAmount
// 		}

// 		// Save EMI schedule
// 		if err := config.DB.Create(&schedule).Error; err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate EMI schedule"})
// 			return
// 		}
// 	}

// 	if err := config.DB.Save(&loan).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update loan"})
// 		return
// 	}

// 	var emis []models.EMI
// 	if loan.Status == "approved" {
// 		config.DB.Where("loan_id = ?", loan.ID).Find(&emis)
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "Loan updated successfully",
// 		"loan":    loan,
// 		"emis":    emis,
// 	})
// }



func UpdateLoanStatus(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Status     string `json:"status"`      // approved / rejected
		Reason     string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var loan models.Loan
	if err := config.DB.First(&loan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Loan not found"})
		return
	}

	if body.Status != "approved" && body.Status != "rejected" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status"})
		return
	}

	// Get user ID and role from context
	userIDInterface, exists := c.Get("id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	roleInterface, exists := c.Get("role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Role not found in context"})
		return
	}

	approverRole, ok := roleInterface.(string)
	if !ok || approverRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not authorized to process the loan request"})
		return
	}

	// Convert userID to string (adjust based on how you stored it)
	ApproverID, ok := userIDInterface.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	// Update loan
	now := time.Now()
	loan.Status = body.Status
	loan.Reason = body.Reason
	loan.ApprovalDate = &now
	loan.ApprovedBy = ApproverID

	if body.Status == "approved" {
		// Generate EMI schedule automatically
		schedule, _ := GenerateEMISchedule(&loan)

		if len(schedule) > 0 {
			loan.EMIAmount = schedule[0].TotalAmount
			loan.RemainingPrincipal = loan.LoanAmount
		}

		if err := config.DB.Create(&schedule).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate EMI schedule"})
			return
		}
	}

	if err := config.DB.Save(&loan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update loan"})
		return
	}

	var emis []models.EMI
	if loan.Status == "approved" {
		config.DB.Where("loan_id = ?", loan.ID).Find(&emis)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Loan updated successfully",
		"loan":    loan,
		"emis":    emis,
	})
}
