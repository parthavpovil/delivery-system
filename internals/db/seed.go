package db

import (
	"fmt"
	"log"

	"github.com/parthavpovil/delivery-system/internals/models"
	"golang.org/x/crypto/bcrypt"
)

func SeedAdmin() {
	var count int64

	DB.Model(&models.User{}).Where("role=?", "admin").Count(&count)

	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

		admin := models.User{
			Name:     "admin",
			Email:    "admin@delivery.com",
			Password: string(hash),
			Role:     "admin",
		}

		err := DB.Create(&admin).Error
		if err != nil {
			log.Print("failed to seed admin", err.Error())
			return
		}
		
		fmt.Println("👑 Default admin created: admin@delivery.com / admin123")
	}else{
		fmt.Println("Admin already exists, skipping seeding")
	}
}
