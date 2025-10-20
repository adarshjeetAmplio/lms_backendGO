package routes

// import (
// 	"github.com/adarshjeetAmplio/lms_backendGO/internal/controllers"
// 	"github.com/gin-gonic/gin"
// )

// func RegisterAdminRoutes(r *gin.RouterGroup){
// 	r.GET("/loans", controllers.GetAllLoans)         // Admin views all loans
// 	r.PUT("/:id/processLoan", controllers.UpdateLoanStatus) // Admin updates status
// }


import (
	"github.com/adarshjeetAmplio/lms_backendGO/internal/controllers"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(r *gin.RouterGroup) {
	// Only admin can access these routes
	adminRoutes := r.Group("/", middlewares.RoleMiddleware("admin"))
	{
		adminRoutes.GET("/loans", controllers.GetAllLoans)
		adminRoutes.PUT("/:id/processLoan", controllers.UpdateLoanStatus)
	}
}