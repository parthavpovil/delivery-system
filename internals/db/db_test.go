package db

import (
	"log"
	"testing"

	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/models"
)

func init() {
	
	err := godotenv.Load("../../.env") // Path relative to test file
	if err != nil {
		log.Printf("Warning: Could not load .env file for tests: %v", err)
	}
}
func TestPostgresConnection(t *testing.T) {
	InitPostgres()

	if DB == nil {
		t.Fatal("database connection failed db is nil")
	}

	err := DB.AutoMigrate(&models.Order{}, &models.User{})
	if err != nil {
		t.Fatalf("failed to migrate models:%v ", err)
	}

	t.Log("Postgres connection and migration completd")
}

func TestRedisConnection(t *testing.T) {
	InitRedis()
	if Redis == nil {
		t.Fatal("redis connection failed")
	}
	t.Log("redis connection completed")
}
