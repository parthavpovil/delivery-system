package service

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
	"gopkg.in/gomail.v2"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: No .env file found in service package: %v", err)
	}
}

func SendStatusUpdate(oderid, userid uint, status string) error {

	to := GetMail(userid)
	if to == "" {
		log.Printf("⚠️ Skipping email for order %d: no recipient found", oderid)
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("FROM_EMAIL"))
	m.SetHeader("To",to)
	m.SetHeader("Subject", fmt.Sprintf("Order #%d Status Update: %s", oderid, status))
	m.SetBody("text/plain", fmt.Sprintf("Your order status is now: %s", status))

	d := gomail.NewDialer(
		os.Getenv("SMTP_SERVER"),
		587,
		os.Getenv("SMTP_USERNAME"),
		os.Getenv("SMTP_PASSWORD"),
	)

	return d.DialAndSend(m)
}

func GetMail(userid uint) string {
	var user models.User
	if err := db.DB.First(&user, userid).Error; err != nil {
		log.Printf(" User %d not found \n", userid)
		return ""
	}
	return user.Email
}
