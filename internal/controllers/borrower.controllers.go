package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/config"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/models"
	"gorm.io/gorm"
)

func BorrowerDetail(ctx *gin.Context){
	ctx.JSON(http.StatusOK, map[string]string{"Name":"Borrower"})
}

// func RequestLoan(c *gin.Context) {
// 	var loan models.Loan
// 	if err := c.ShouldBindJSON(&loan); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
// 	loan.UserID = c.id;
// 	loan.Status = "pending"
// 	loan.CreatedAt = time.Now()
// 	loan.UpdatedAt = time.Now()

// 	if err := config.DB.Create(&loan).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create loan request"})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"message": "Loan request submitted successfully",
// 		"loan":    loan,
// 	})
// }



func RequestLoan(c *gin.Context) {
	var loan models.Loan
	if err := c.ShouldBindJSON(&loan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (stored in middleware)
	userIDInterface, exists := c.Get("id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	// Convert to correct type if necessary
	userID, ok := userIDInterface.(string) // or uint, depends on how you stored it in the token
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	loan.UserID = userID
	loan.Status = "pending"
	loan.CreatedAt = time.Now()
	loan.UpdatedAt = time.Now()

	if err := config.DB.Create(&loan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create loan request"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Loan request submitted successfully",
		"loan":    loan,
		"success": true,
	})
}

func GetLoans(c *gin.Context) {
	// userID := c.Param("user_id")
	var loans []models.Loan

	userIDInterface, exists := c.Get("id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	// Convert to correct type if necessary
	userID, ok := userIDInterface.(string) // or uint, depends on how you stored it in the token
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	// if err := config.DB.
	// 	Where("user_id = ?", userID).
	// 	Preload("EMIs").
	// 	Order("created_at desc").
	// 	Find(&loans).Error; err != nil {
		
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch loans"})
	// 	return
	// }

	if err := config.DB.
    Where("user_id = ?", userID).
    Preload("EMIs", func(db *gorm.DB) *gorm.DB {
        return db.Order("due_date ASC") // oldest EMI first
    }).
    Order("created_at desc").
    Find(&loans).Error; err != nil {
    
    c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch loans"})
    return
}


	c.JSON(http.StatusOK, loans)
}

func PayEMI(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get EMI ID from URL
		emiID := c.Param("emi_id")

		var emi models.EMI
		if err := db.Preload("Payments").First(&emi, emiID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "EMI not found"})
			return
		}

		// Check if EMI is already paid
		if emi.Status == "paid" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "EMI is already paid"})
			return
		}

		// Update EMI
		now := time.Now()
		emi.Status = "paid"
		emi.PaidDate = &now

		if err := db.Save(&emi).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update EMI"})
			return
		}

		// Create Payment record
		payment := models.Payment{
			EMIID:       emi.ID,
			AmountPaid:  emi.TotalAmount,
			PaymentDate: now,
			PaymentMode: "Cash",
			Remarks:     "Paid via cash",
		}

		if err := db.Create(&payment).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create payment"})
			return
		}

		// Update Loan remaining principal
		var loan models.Loan
		if err := db.First(&loan, emi.LoanID).Error; err == nil {
			loan.RemainingPrincipal -= emi.PrincipalComponent
			if loan.RemainingPrincipal < 0 {
				loan.RemainingPrincipal = 0
			}
			db.Save(&loan)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "EMI paid successfully",
			"emi":     emi,
			"payment": payment,
			"loan":    loan,
		})
	}
}