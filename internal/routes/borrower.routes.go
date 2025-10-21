package routes

// import (
// 	"github.com/adarshjeetAmplio/lms_backendGO/internal/controllers"
// 	"github.com/gin-gonic/gin"
// )

// func RegisterBorrowerRoutes(r *gin.RouterGroup){
// 	r.POST("/request", controllers.RequestLoan) // Borrower creates loan request
// 	r.GET("/:user_id/loans", controllers.GetLoans) // Borrower creates loan request
// }


import (
	"github.com/adarshjeetAmplio/lms_backendGO/internal/controllers"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterBorrowerRoutes(r *gin.RouterGroup) {
	// Only user role can access these routes
	userRoutes := r.Group("/", middlewares.RoleMiddleware("user"))
	{
		userRoutes.POST("/request", controllers.RequestLoan) // Borrower creates loan request
		userRoutes.GET("/loans", controllers.GetLoans) // Borrower creates loan request
		// userRoutes.POST("/payEMI", controllers.PayEMI) // Borrower creates loan request
	}
}