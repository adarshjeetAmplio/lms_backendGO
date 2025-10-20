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