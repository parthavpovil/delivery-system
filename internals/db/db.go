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

func InitPostgres() {
	dsn := fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=5436 sslmode=disable",
		os.Getenv("DB_USER"),os.Getenv("DB_PASS"),os.Getenv("DB_NAME"))

		var err error
		DB,err =gorm.Open(postgres.Open(dsn),&gorm.Config{})

		if err!=nil{
			log.Fatal("failed to connect to postgress",err)
		}
		sqlDb,_:=DB.DB()
		err=sqlDb.Ping()
		if err!=nil{
			log.Fatal("postgres not reachable",err)
		}

		fmt.Println("connected to postgress ✅")
}

func InitRedis(){
	Redis =redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	_,err:=Redis.Ping(Ctx).Result()
	if err!=nil{
		log.Fatal("Failed to connect to Redis:", err)

	}
	fmt.Println("connected to redis ✅")

}
