package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
	"github.com/parthavpovil/delivery-system/internals/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("No env file found, using sytem env")
	}

	db.InitPostgres()
	db.InitRedis()

	// Run migrations first
	db.DB.AutoMigrate(&models.User{}, &models.Order{})
	
	// Then seed admin user
	db.SeedAdmin()

	r := routes.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server running on port", port)
	r.Run(":" + port)
}
