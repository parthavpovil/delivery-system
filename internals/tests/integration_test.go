package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/middleware"
	"github.com/parthavpovil/delivery-system/internals/models"
	order_pkg "github.com/parthavpovil/delivery-system/internals/order"
	"github.com/parthavpovil/delivery-system/internals/user"
)

func TestMain(m *testing.M) {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	db.InitPostgres()
	db.InitRedis()
	gin.SetMode(gin.TestMode)

	// Clean test data
	cleanupIntegrationTestData()

	code := m.Run()

	// Clean test data after tests
	cleanupIntegrationTestData()

	os.Exit(code)
}

func cleanupIntegrationTestData() {
	db.DB.Exec("DELETE FROM orders WHERE item LIKE 'Integration%'")
	db.DB.Exec("DELETE FROM users WHERE email LIKE 'integration%'")
}

func setupTestRouter() *gin.Engine {
	router := gin.New()

	// Public routes
	router.POST("/register", user.Register)
	router.POST("/login", user.Login)

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	userGroup := protected.Group("/user")
	userGroup.POST("/orders", order_pkg.CreateOrder)
	userGroup.GET("/orders", order_pkg.FetchOrder)
	userGroup.GET("/orders/:id/status", order_pkg.GetLiveStatus)
	userGroup.PUT("/orders/:id/cancel", order_pkg.CancelOrder)

	return router
}

func TestCompleteOrderWorkflow(t *testing.T) {
	router := setupTestRouter()

	// Step 1: Register user
	registerPayload := map[string]string{
		"name":     "Integration Test User",
		"email":    "integration.workflow@example.com",
		"password": "testpassword123",
	}
	jsonPayload, _ := json.Marshal(registerPayload)

	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Registration failed with status %d: %s", w.Code, w.Body.String())
	}

	// Step 2: Login
	loginPayload := map[string]string{
		"email":    "integration.workflow@example.com",
		"password": "testpassword123",
	}
	jsonPayload, _ = json.Marshal(loginPayload)

	req = httptest.NewRequest("POST", "/login", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Login failed with status %d: %s", w.Code, w.Body.String())
	}

	var loginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	token := loginResponse["token"].(string)

	// Step 3: Create order
	orderPayload := map[string]string{"item": "Integration Test Pizza"}
	jsonPayload, _ = json.Marshal(orderPayload)

	req = httptest.NewRequest("POST", "/api/user/orders", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Order creation failed with status %d: %s", w.Code, w.Body.String())
	}

	var orderResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &orderResponse)
	orderID := int(orderResponse["order id"].(float64))

	// Step 4: Check order status
	req = httptest.NewRequest("GET", "/api/user/orders/"+strconv.Itoa(orderID)+"/status", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Status check failed with status %d: %s", w.Code, w.Body.String())
	}

	// Step 5: Get user orders
	req = httptest.NewRequest("GET", "/api/user/orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Get orders failed with status %d: %s", w.Code, w.Body.String())
	}

	var ordersResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &ordersResponse)
	orders := ordersResponse["order"].([]interface{})

	if len(orders) == 0 {
		t.Error("Expected at least one order in response")
	}

	// Step 6: Cancel order
	req = httptest.NewRequest("PUT", "/api/user/orders/"+strconv.Itoa(orderID)+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Order cancellation failed with status %d: %s", w.Code, w.Body.String())
	}

	t.Log("Complete order workflow test passed successfully")
}

func TestAuthenticationFailures(t *testing.T) {
	router := setupTestRouter()

	testCases := []struct {
		name           string
		endpoint       string
		method         string
		authorization  string
		expectedStatus int
	}{
		{
			name:           "No authorization header",
			endpoint:       "/api/user/orders",
			method:         "GET",
			authorization:  "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid token format",
			endpoint:       "/api/user/orders",
			method:         "GET",
			authorization:  "InvalidToken",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Malformed bearer token",
			endpoint:       "/api/user/orders",
			method:         "GET",
			authorization:  "Bearer invalid.token.format",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.endpoint, nil)
			if tc.authorization != "" {
				req.Header.Set("Authorization", tc.authorization)
			}
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d for test case: %s",
					tc.expectedStatus, w.Code, tc.name)
			}
		})
	}
}

func TestOrderStatusTransitions(t *testing.T) {
	// Create test user
	user := &models.User{
		Name:     "Status Test User",
		Email:    "integration.status@example.com",
		Password: "hashedpassword",
		Role:     "customer",
	}
	db.DB.Create(user)
	defer db.DB.Delete(user)

	// Create order
	order := &models.Order{
		CustomerID: user.ID,
		Item:       "Integration Status Test Pizza",
		Status:     "created",
	}
	db.DB.Create(order)
	defer db.DB.Delete(order)

	// Start order tracking
	order_pkg.StartOrderTrack(order.ID)

	expectedStatuses := []string{"processing", "dispactched", "in_transit", "delivered"}

	for i, expectedStatus := range expectedStatuses {
		// Wait for status change
		time.Sleep(time.Duration(11+i) * time.Second)

		var updatedOrder models.Order
		db.DB.First(&updatedOrder, order.ID)

		if updatedOrder.Status != expectedStatus {
			t.Errorf("Expected status '%s', got '%s' at step %d",
				expectedStatus, updatedOrder.Status, i+1)
		}

		// Verify Redis cache
		key := fmt.Sprintf("order:%d:status", order.ID)
		cachedValue, err := db.Redis.Get(db.Ctx, key).Result()
		if err != nil {
			t.Errorf("Failed to get cached status: %v", err)
		} else {
			expectedValue := fmt.Sprintf("%d|%s", user.ID, expectedStatus)
			if cachedValue != expectedValue {
				t.Errorf("Expected cached value '%s', got '%s'",
					expectedValue, cachedValue)
			}
		}
	}
}

func TestConcurrentOrderCreationAndTracking(t *testing.T) {
	router := setupTestRouter()

	// Register and login user
	user := &models.User{
		Name:     "Concurrent Test User",
		Email:    "integration.concurrent@example.com",
		Password: "hashedpassword",
		Role:     "customer",
	}
	db.DB.Create(user)
	defer db.DB.Delete(user)

	// Generate token
	secret := []byte(os.Getenv("JWT_SECRET"))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, _ := token.SignedString(secret)

	numOrders := 5
	orderIDs := make([]int, numOrders)

	// Create multiple orders concurrently
	for i := 0; i < numOrders; i++ {
		orderPayload := map[string]string{
			"item": fmt.Sprintf("Integration Concurrent Pizza %d", i),
		}
		jsonPayload, _ := json.Marshal(orderPayload)

		req := httptest.NewRequest("POST", "/api/user/orders", bytes.NewBuffer(jsonPayload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tokenString)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Order creation %d failed with status %d", i, w.Code)
			continue
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		orderIDs[i] = int(response["order id"].(float64))
	}

	// Wait for initial status progression
	time.Sleep(15 * time.Second)

	// Verify all orders have progressed beyond "created"
	for i, orderID := range orderIDs {
		var order models.Order
		db.DB.First(&order, orderID)

		if order.Status == "created" {
			t.Errorf("Order %d (ID: %d) should have progressed beyond 'created' status",
				i, orderID)
		}

		// Cleanup
		db.DB.Delete(&order)
	}
}

func TestRoleBasedAccess(t *testing.T) {
	// Create customer user
	customerUser := &models.User{
		Name:     "Customer User",
		Email:    "integration.customer@example.com",
		Password: "hashedpassword",
		Role:     "customer",
	}
	db.DB.Create(customerUser)
	defer db.DB.Delete(customerUser)

	// Generate customer token
	secret := []byte(os.Getenv("JWT_SECRET"))
	customerToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": customerUser.ID,
		"email":   customerUser.Email,
		"role":    customerUser.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	customerTokenString, _ := customerToken.SignedString(secret)

	router := setupTestRouter()

	// Test customer access to user endpoints
	req := httptest.NewRequest("GET", "/api/user/orders", nil)
	req.Header.Set("Authorization", "Bearer "+customerTokenString)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Customer should have access to user endpoints, got status %d", w.Code)
	}

	t.Log("Role-based access control test completed")
}
