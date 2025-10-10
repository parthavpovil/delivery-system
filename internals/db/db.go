package db

import (
	"context"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB    *gorm.DB
	Redis *redis.Client
	Ctx   = context.Background()
)

func getEnvWithFallback(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func InitPostgres() {
	dbUser := getEnvWithFallback("DB_USER", "admin")
	dbPass := getEnvWithFallback("DB_PASS", "admin")
	dbName := getEnvWithFallback("DB_NAME", "deliverydb")
	dbHost := getEnvWithFallback("DB_HOST", "localhost")
	dbPort := getEnvWithFallback("DB_PORT", "5436")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbHost, dbUser, dbPass, dbName, dbPort)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("failed to connect to postgress", err)
	}
	sqlDb, _ := DB.DB()
	err = sqlDb.Ping()
	if err != nil {
		log.Fatal("postgres not reachable", err)
	}

	fmt.Println("connected to postgress ✅")
}

func InitRedis() {
	redisAddr := getEnvWithFallback("REDIS_ADDR", "localhost:6379")

	Redis = redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	_, err := Redis.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)

	}
	fmt.Println("connected to redis ✅")

}
