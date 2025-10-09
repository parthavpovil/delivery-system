package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/middleware"
	"github.com/parthavpovil/delivery-system/internals/models"
	"github.com/parthavpovil/delivery-system/internals/user"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("No env file found, using sytem env")
	}

	db.InitPostgres()
	db.InitRedis()

	db.DB.AutoMigrate(&models.User{},&models.Order{})
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Delivery Management System Running",
		})
	})

	api:=r.Group("/api")
	{
		api.POST("/register",user.Register)
		api.POST("/login",user.Login)

		protected :=api.Group("/user")
		protected.Use(middleware.AuthMiddleware(),middleware.CustomerOnly())
		{
			protected.GET("/profile",func(c *gin.Context) {
				id,_:=c.Get("user_id")
				c.JSON(200,gin.H{
					"message":"welcome",
					"user":id,
				})
			})
		}

		admin:=api.Group("/admin")
		admin.Use(middleware.AuthMiddleware(),middleware.AdminOnly())
		{
			admin.GET("/dashboard",func(c *gin.Context) {
				c.JSON(200,gin.H{
					"messagee":"welcome admin",
				})
			})
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server running on port", port)
	r.Run(":" + port)
}
