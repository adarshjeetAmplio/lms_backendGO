package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/adarshjeetAmplio/lms_backendGO/internal/routes"
	"github.com/gin-contrib/cors"
)

func newHttpServer() {
	// Creates a router without any middleware by default
	
	router := gin.New()

	// Recovery middleware recovers from any panics and writes a 500 if there was one.
	router.Use(gin.Recovery())

	router.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Content-Type", "Authorization"},
        AllowCredentials: true,
        MaxAge: 12 * time.Hour,
    }))

	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "BIG PONG")
	})

	apiBorrowerRouter := router.Group("/api/borrower")
	apiAdminRouter := router.Group("/api/admin")

	// register v1 routes
	routes.RegisterBorrowerRoutes(apiBorrowerRouter)
	routes.RegisterAdminRoutes(apiAdminRouter)

	// run http server on port 8080
	router.Run(":8080")
}



// import (
//     "github.com/gin-gonic/gin"
//     "github.com/gin-contrib/cors"
//     "time"
// )

// func newHttpServer() {
//     router := gin.New()
//     router.Use(gin.Recovery())

//     // CORS middleware
//     router.Use(cors.New(cors.Config{
//         AllowOrigins:     []string{"http://localhost:5173"},
//         AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
//         AllowHeaders:     []string{"Content-Type", "Authorization"},
//         AllowCredentials: true,
//         MaxAge: 12 * time.Hour,
//     }))

//     router.GET("/ping", func(c *gin.Context) {
//         c.String(200, "BIG PONG")
//     })

//     apiBorrowerRouter := router.Group("/api/borrower")
//     apiAdminRouter := router.Group("/api/admin")

//     // register routes
//     routes.RegisterBorrowerRoutes(apiBorrowerRouter)
//     routes.RegisterAdminRoutes(apiAdminRouter)

//     router.Run(":8080")
// }
