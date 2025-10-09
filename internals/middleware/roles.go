package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc{
	return func(c *gin.Context) {
		role :=c.GetString("role")

		if role !="admin"{
			c.JSON(http.StatusUnauthorized,gin.H{
				"error":"Admin Access only",
			})
			c.Abort()
			return 
		}
		c.Next()
	}
}

func CustomerOnly() gin.HandlerFunc{
	return func(c *gin.Context) {

		role :=c.GetString("role")

		if role !="customer"{
			c.JSON(http.StatusUnauthorized,gin.H{
				"error":"customer access only",
			})
			c.Abort()
			return 
		}
		c.Next()
	}
}
