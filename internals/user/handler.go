package user

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
		return
	}
	var existingUser models.User

	err := db.DB.Where("email=?", req.Email).First(&existingUser).Error

	if err ==nil {
		c.JSON(http.StatusConflict, gin.H{
			"message": "User already exist",
		})
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error hashing password",
		})
		return
	}
	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     "customer",
	}

	err = db.DB.Create(&user).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error adding user to databse",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user created succesdfully",
	})
}

func Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "wrong format",
		})
		return
	}
	var user models.User

	err = db.DB.Where("email= ?", req.Email).First(&user).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user dont exist",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
		})
		return
	}

	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,jwt.MapClaims{
		"user_id":user.ID,
		"email":user.Email,
		"role":user.Role,
		"exp":time.Now().Add(time.Hour*24).Unix(),
	})

	secret :=[]byte(os.Getenv("JWT_SECRET"))

	tokenString,err :=token.SignedString(secret)

	if err !=nil{
		c.JSON(http.StatusInternalServerError,gin.H{
			"error":"error generating tokens",
		})
		return
	}
	c.JSON(200,gin.H{
		"token":tokenString,
		"user":gin.H{
			"user_id":user.ID,
			"name":user.Name,
			"email":user.Email,
			"role":user.Role,
		},
	})

}
