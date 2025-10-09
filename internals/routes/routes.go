package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/parthavpovil/delivery-system/internals/middleware"
	"github.com/parthavpovil/delivery-system/internals/user"
	"github.com/parthavpovil/delivery-system/internals/order"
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

		// Customer routes
		userGroup := api.Group("/user")
		userGroup.Use(middleware.AuthMiddleware(), middleware.CustomerOnly())
		{	
			userGroup.GET("/profile",func(c *gin.Context) {
				id,_:=c.Get("user_id")
				c.JSON(200,gin.H{
					"message":"welcome",
					"user":id,
				})
			})
			userGroup.POST("/orders", order.CreateOrder)
			userGroup.GET("/orders", order.FetchOrder)
			userGroup.PUT("/orders/:id/cancel", order.CancelOrder)
			userGroup.GET("/orders/:id/status", order.GetLiveStatus)
		}

		// Admin routes
		adminGroup := api.Group("/admin")
		adminGroup.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
		{	adminGroup.GET("/dashboard",func(c *gin.Context) {
				c.JSON(200,gin.H{
					"messagee":"welcome admin",
				})
			})
			adminGroup.GET("/orders", order.FetchOrder)
			adminGroup.PUT("/orders/:id/cancel", order.CancelOrder)
		}
	}

	return r
}
