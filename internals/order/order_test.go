package order

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
)

func TestMain(m *testing.M) {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	db.InitPostgres()
	db.InitRedis()
	gin.SetMode(gin.TestMode)

	// Clean test data before running tests
	cleanupTestData()

	code := m.Run()

	// Clean test data after running tests
	cleanupTestData()

	os.Exit(code)
}

func cleanupTestData() {
	db.DB.Exec("DELETE FROM orders WHERE item LIKE 'Test%'")
	db.DB.Exec("DELETE FROM users WHERE email LIKE 'test%'")
}

func generateTestToken(userID uint, email, role string) (string, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString(secret)
}

func createTestUser(email, role string) *models.User {
	user := &models.User{
		Name:     "Test User",
		Email:    email,
		Password: "hashedpassword",
		Role:     role,
	}
	db.DB.Create(user)
	return user
}

func TestOrderCreation(t *testing.T) {
	user := createTestUser("test.creation@example.com", "customer")
	defer db.DB.Delete(user)

	token, err := generateTestToken(user.ID, user.Email, user.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	router := gin.New()
	router.POST("/orders", func(c *gin.Context) {
		c.Set("user_id", float64(user.ID))
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		CreateOrder(c)
	})

	payload := map[string]string{"item": "Test Pizza"}
	jsonPayload, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Response: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["message"] != "order created" {
		t.Errorf("Expected 'order created' message, got %v", response)
	}

	// Verify order exists in database
	orderID := uint(response["order id"].(float64))
	var order models.Order
	if err := db.DB.First(&order, orderID).Error; err != nil {
		t.Errorf("Order not found in database: %v", err)
	} else {
		defer db.DB.Delete(&order)

		if order.Item != "Test Pizza" {
			t.Errorf("Expected item 'Test Pizza', got '%s'", order.Item)
		}
		if order.CustomerID != user.ID {
			t.Errorf("Expected CustomerID %d, got %d", user.ID, order.CustomerID)
		}
		if order.Status != "created" {
			t.Errorf("Expected status 'created', got '%s'", order.Status)
		}
	}
}

func TestOrderStatusProgression(t *testing.T) {
	user := createTestUser("test.progression@example.com", "customer")
	defer db.DB.Delete(user)

	// Create order directly
	order := models.Order{
		CustomerID: user.ID,
		Item:       "Test Status Pizza",
		Status:     "created",
	}
	db.DB.Create(&order)
	defer db.DB.Delete(&order)

	// Start tracking
	StartOrderTrack(order.ID)

	// Wait for first status change (processing)
	time.Sleep(11 * time.Second)

	var updatedOrder models.Order
	db.DB.First(&updatedOrder, order.ID)

	if updatedOrder.Status != "processing" {
		t.Errorf("Expected status 'processing', got '%s'", updatedOrder.Status)
	}

	// Check Redis cache
	key := "order:" + strconv.Itoa(int(order.ID)) + ":status"
	cachedValue, err := db.Redis.Get(db.Ctx, key).Result()
	if err != nil {
		t.Errorf("Failed to get cached status: %v", err)
	} else {
		expectedValue := strconv.Itoa(int(user.ID)) + "|processing"
		if cachedValue != expectedValue {
			t.Errorf("Expected cached value '%s', got '%s'", expectedValue, cachedValue)
		}
	}
}

func TestOrderCancellation(t *testing.T) {
	user := createTestUser("test.cancellation@example.com", "customer")
	defer db.DB.Delete(user)

	token, err := generateTestToken(user.ID, user.Email, user.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Create order
	order := models.Order{
		CustomerID: user.ID,
		Item:       "Test Cancel Pizza",
		Status:     "created",
	}
	db.DB.Create(&order)
	defer db.DB.Delete(&order)

	// Start tracking
	StartOrderTrack(order.ID)

	// Cancel order via API
	router := gin.New()
	router.PUT("/orders/:id/cancel", func(c *gin.Context) {
		c.Set("user_id", float64(user.ID))
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		CancelOrder(c)
	})

	req := httptest.NewRequest("PUT", "/orders/"+strconv.Itoa(int(order.ID))+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Response: %s", w.Code, w.Body.String())
	}

	// Verify cancellation
	var cancelledOrder models.Order
	db.DB.First(&cancelledOrder, order.ID)

	if !cancelledOrder.Cancelled {
		t.Error("Order should be marked as cancelled")
	}
	if cancelledOrder.Status != "cancelled" {
		t.Errorf("Expected status 'cancelled', got '%s'", cancelledOrder.Status)
	}

	// Wait to ensure tracking stops and status doesn't change
	time.Sleep(15 * time.Second)

	db.DB.First(&cancelledOrder, order.ID)
	if cancelledOrder.Status != "cancelled" {
		t.Errorf("Order status should remain 'cancelled', got '%s'", cancelledOrder.Status)
	}
}

func TestConcurrentOrderHandling(t *testing.T) {
	numOrders := 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]bool, numOrders)

	user := createTestUser("test.concurrent@example.com", "customer")
	defer db.DB.Delete(user)

	token, err := generateTestToken(user.ID, user.Email, user.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	router := gin.New()
	router.POST("/orders", func(c *gin.Context) {
		c.Set("user_id", float64(user.ID))
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		CreateOrder(c)
	})

	// Create multiple orders concurrently
	for i := 0; i < numOrders; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			payload := map[string]string{"item": "Test Concurrent Pizza " + strconv.Itoa(index)}
			jsonPayload, _ := json.Marshal(payload)

			req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			mu.Lock()
			results[index] = w.Code == http.StatusOK
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// Verify all orders were created successfully
	successCount := 0
	for _, success := range results {
		if success {
			successCount++
		}
	}

	if successCount != numOrders {
		t.Errorf("Expected %d successful orders, got %d", numOrders, successCount)
	}

	// Verify orders exist in database
	var orderCount int64
	db.DB.Model(&models.Order{}).Where("customer_id = ? AND item LIKE ?", user.ID, "Test Concurrent Pizza%").Count(&orderCount)

	if int(orderCount) != numOrders {
		t.Errorf("Expected %d orders in database, got %d", numOrders, orderCount)
	}

	// Cleanup concurrent test orders
	db.DB.Where("customer_id = ? AND item LIKE ?", user.ID, "Test Concurrent Pizza%").Delete(&models.Order{})
}

func TestAuthenticationIntegration(t *testing.T) {
	user := createTestUser("test.auth@example.com", "customer")
	defer db.DB.Delete(user)

	// Test without authentication
	router := gin.New()
	router.POST("/orders", CreateOrder)

	payload := map[string]string{"item": "Test Auth Pizza"}
	jsonPayload, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Should fail without proper authentication context
	if w.Code == http.StatusOK {
		t.Error("Order creation should fail without authentication")
	}
}

func TestInvalidOrderData(t *testing.T) {
	user := createTestUser("test.invalid@example.com", "customer")
	defer db.DB.Delete(user)

	token, err := generateTestToken(user.ID, user.Email, user.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	router := gin.New()
	router.POST("/orders", func(c *gin.Context) {
		c.Set("user_id", float64(user.ID))
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		CreateOrder(c)
	})

	// Test with empty item
	payload := map[string]string{"item": ""}
	jsonPayload, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code == http.StatusOK {
		t.Error("Order creation should fail with empty item")
	}
}
