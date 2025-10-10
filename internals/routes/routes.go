package routes

import (
	_"net/http"
	_"strconv"

	"github.com/gin-gonic/gin"
	"github.com/parthavpovil/delivery-system/internals/middleware"
	"github.com/parthavpovil/delivery-system/internals/order"
	"github.com/parthavpovil/delivery-system/internals/user"
	_"github.com/parthavpovil/delivery-system/internals/service"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Delivery Management System Running",
		})
	})
	api := r.Group("/api")
	{
		// Public routes
		api.POST("/register", user.Register)
		api.POST("/login", user.Login)
		///TEST TEST
		// api.GET("/test-user/:id", func(c *gin.Context) {
		// 	userID := c.Param("id")
		// 	id, err := strconv.ParseUint(userID, 10, 32)
		// 	if err != nil {
		// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		// 		return
		// 	}

		// 	// Test getMail function
		// 	email := service.GetMail(uint(id)) // We'll need to export this

		// 	c.JSON(http.StatusOK, gin.H{
		// 		"user_id": id,
		// 		"email":   email,
		// 		"found":   email != "",
		// 	})
		// })

		// Customer routes
		userGroup := api.Group("/user")
		userGroup.Use(middleware.AuthMiddleware(), middleware.CustomerOnly())
		{
			userGroup.GET("/profile", func(c *gin.Context) {
				id, _ := c.Get("user_id")
				c.JSON(200, gin.H{
					"message": "welcome",
					"user":    id,
				})
			})
			userGroup.POST("/orders", order.CreateOrder)
			userGroup.GET("/orders/:id", order.FetchAOrder)
			userGroup.GET("/orders", order.FetchOrder)
			userGroup.PUT("/orders/:id/cancel", order.CancelOrder)
			userGroup.GET("/orders/:id/status", order.GetLiveStatus)
		}

		// Admin routes
		adminGroup := api.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
		{
			adminGroup.GET("/dashboard", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"messagee": "welcome admin",
				})
			})
			adminGroup.GET("/orders", order.FetchOrder)
			adminGroup.GET("/orders/:id", order.FetchAOrder)
			adminGroup.PUT("/orders/:id/cancel", order.CancelOrder)
			adminGroup.GET("/orders/:id/status", order.GetLiveStatus)

			///

		}
	}

	return r
}
