package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sony/gobreaker"

	"github.com/hodeifa/hyperlocal-backend/api-gateway/config"
	"github.com/hodeifa/hyperlocal-backend/api-gateway/internal/middleware"
	pb "github.com/hodeifa/hyperlocal-backend/proto/customer/v1"
)

// SetupRouter mendaftarkan semua route API v1.
func SetupRouter(
	r *gin.Engine,
	cfg *config.Config,
	customerClient pb.CustomerServiceClient,
	customerCB *gobreaker.CircuitBreaker,
) {
	// Inisialisasi handler dengan dependency gRPC
	authHandler := NewAuthHandler(customerClient, customerCB)

	// Inisialisasi middleware JWT (sesuaikan dengan nama middleware JWT Anda)
	jwtAuth := middleware.JWTAuthMiddleware(middleware.JWTAuthConfig{
		SecretKey: cfg.JWTSecret,
	})

	// =============================================
	// A. PUBLIC ROUTES — /api/v1/auth/customer/
	// =============================================
	authCustomer := r.Group("/api/v1/auth/customer")
	authCustomer.POST("/register", authHandler.Register)
	authCustomer.POST("/verify-otp", authHandler.VerifyOTP)
	authCustomer.POST("/refresh", authHandler.RefreshToken)

	// Debug endpoint (development only)
	if cfg.Env == "development" {
		authCustomer.GET("/debug/otp", authHandler.DebugGetOTP)
	}

	// Protected auth routes (butuh JWT)
	authCustomerProtected := authCustomer.Group("")
	authCustomerProtected.Use(jwtAuth, middleware.RoleGuard())
	authCustomerProtected.POST("/revoke_all", authHandler.RevokeAll)

	// =============================================
	// B. PROTECTED ROUTES — /api/v1/customer/
	// =============================================
	api := r.Group("/api/v1")
	customer := api.Group("/customer")
	customer.Use(jwtAuth, middleware.RoleGuard())
	customer.GET("/profile", handleGetProfile)
	customer.PUT("/profile", handleUpdateProfile)
	customer.GET("/addresses", handleGetAddresses)
	customer.POST("/addresses", handleCreateAddress)
	customer.DELETE("/addresses/:id", handleDeleteAddress)
}

// =============================================
// STUB HANDLERS — will be replaced with real implementation
// di sprint berikutnya. Untuk sekarang return 501.
// =============================================

func handleGetProfile(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "not_implemented",
		"message": "Handler get profile belum diimplementasikan",
	})
}

func handleUpdateProfile(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "not_implemented",
		"message": "Handler update profile belum diimplementasikan",
	})
}

func handleGetAddresses(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "not_implemented",
		"message": "Handler get addresses belum diimplementasikan",
	})
}

func handleCreateAddress(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "not_implemented",
		"message": "Handler create address belum diimplementasikan",
	})
}

func handleDeleteAddress(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error":   "not_implemented",
		"message": "Handler delete address belum diimplementasikan",
	})
}
