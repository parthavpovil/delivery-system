package order

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
)

func CreateOrder(c *gin.Context) {
	var req struct {
		Item string `json:"item"`
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
		return
	}

	id, _ := c.Get("user_id")
	userID := uint(id.(float64))

	order := models.Order{
		CustomerID: userID,
		Item:       req.Item,
		Status:     "created",
	}

	err = db.DB.Create(&order).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error creating order",
		})
		return
	}
	StartOrderTrack(order.ID)
	c.JSON(200, gin.H{
		"message":  "order created",
		"order id": order.ID,
	})
}
func FetchAOrder(c *gin.Context) {
	id := c.Param("id")
	role := c.GetString("role")
	userid, _ := c.Get("user_id")
	userID := uint(userid.(float64))

	var order models.Order

	err := db.DB.First(&order, id).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "order does not exist",
		})
		return
	}

	if role == "customer" && order.CustomerID != userID {
		c.JSON(http.StatusUnauthorized, gin.H{
			"eror": "you can view only your orders",
		})
		return
	}
	c.JSON(http.StatusOK,order)
}

func FetchOrder(c *gin.Context) {
	role := c.GetString("role")
	Id, _ := c.Get("user_id")
	userId := uint(Id.(float64))

	var orders []models.Order
	query := db.DB

	if role == "customer" {
		query = query.Where("customer_id=?", userId)
	}
	err := query.Find(&orders).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetdh orders"})
		return
	}

	c.JSON(200, gin.H{
		"order": orders,
	})
}

func CancelOrder(c *gin.Context) {
	id := c.Param("id")
	role := c.GetString("role")
	userid, _ := c.Get("user_id")
	userID := uint(userid.(float64))

	var order models.Order

	err := db.DB.First(&order, id).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "order does not exist",
		})
		return
	}

	if role == "customer" && order.CustomerID != userID {
		c.JSON(http.StatusUnauthorized, gin.H{
			"eror": "you can cancel only your orders",
		})
		return
	}

	if order.Cancelled {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "order is already cancelled",
		})
		return
	}

	if order.Status == "delivered" {
		c.JSON(http.StatusBadRequest, gin.H{
			"eror": "you can't cancel order that has been delivered",
		})
		return
	}
	order.Cancelled = true
	order.Status = "cancelled"
	db.DB.Save(&order)

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled"})

}

func GetLiveStatus(c *gin.Context) {
	id := c.Param("id")
	role := c.GetString("role")
	reqid, _ := c.Get("user_id")
	requesterID := uint(reqid.(float64))

	key := fmt.Sprintf("order:%s:status", id)
	value, err := db.Redis.Get(db.Ctx, key).Result()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found or not started"})
		return
	}

	var customerID uint
	var status string
	fmt.Sscanf(value, "%d|%s", &customerID, &status)

	if role == "customer" && requesterID != customerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You cannot track other users' orders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}
