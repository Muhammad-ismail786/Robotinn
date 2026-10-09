package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	addressesapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/application"
	addressespostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/infrastructure/postgres"
	addresseshttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/addresses/transport/http"

	customersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/application"
	customerspostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/infrastructure/postgres"
	customershttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/customers/transport/http"

	"github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/application"
	identitypostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/infrastructure/postgres"
	identityhttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/identity/transport/http"

	ordersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/application"
	orderspostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/infrastructure/postgres"
	ordershttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/orders/transport/http"
	ridersapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/application"
	riderspostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/infrastructure/postgres"
	ridershttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/riders/transport/http"
	"github.com/muhammad-ismail786/robotinn/backend/internal/platform/auth"
	"github.com/muhammad-ismail786/robotinn/backend/internal/platform/config"
	"github.com/muhammad-ismail786/robotinn/backend/internal/platform/database"
	"github.com/muhammad-ismail786/robotinn/backend/internal/platform/httpserver"

	trackingapplication "github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/application"
	trackingpostgres "github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/infrastructure/postgres"
	trackinghttp "github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/transport/http"
	trackingws "github.com/muhammad-ismail786/robotinn/backend/internal/modules/tracking/transport/ws"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.New(ctx, database.Config{
		URL: cfg.DatabaseURL,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	identityRepo := identitypostgres.NewUserRepository(db)
	refreshTokenRepo := identitypostgres.NewRefreshTokenRepository(db)
	otpRepo := identitypostgres.NewOTPRepository(db)

	profileRepo := customerspostgres.NewProfileRepository(db)
	profileService := customersapplication.NewProfileService(profileRepo)
	profileHandler := customershttp.NewProfileHandler(profileService)

	addressRepo := addressespostgres.NewAddressRepository(db)
	addressService := addressesapplication.NewAddressService(addressRepo)
	addressHandler := addresseshttp.NewAddressHandler(addressService)

	orderRepo := orderspostgres.NewOrderRepository(db)
	orderService := ordersapplication.NewOrderService(orderRepo)

	riderRepo := riderspostgres.NewRiderRepository(db)
	riderService := ridersapplication.NewRiderService(riderRepo)
	riderHandler := ridershttp.NewRiderHandler(riderService)

	orderHandler := ordershttp.NewOrderHandler(
		orderService,
		riderService,
	)
	locationRepo := trackingpostgres.NewRiderLocationRepository(db)

	locationService := trackingapplication.NewLocationService(
		locationRepo,
	)

	locationHandler := trackinghttp.NewLocationHandler(
		locationService,
		riderService,
	)
	locationHub := trackingws.NewHub()
	locationWSHandler := trackingws.NewLocationHandler(
		locationHub,
		riderService,
		locationService,
		orderService,
	)

	registerUseCase := application.NewRegisterUseCase(
		identityRepo,
	)

	loginUseCase := application.NewLoginUseCase(
		identityRepo,
	)

	refreshTokenUseCase := application.NewRefreshTokenUseCase(
		refreshTokenRepo,
	)

	logoutUseCase := application.NewLogoutUseCase(
		refreshTokenRepo,
	)

	forgotPasswordUseCase := application.NewForgotPasswordUseCase(
		identityRepo,
		otpRepo,
	)

	verifyResetOTPUseCase := application.NewVerifyResetOTPUseCase(
		identityRepo,
		otpRepo,
	)

	resetPasswordUseCase := application.NewResetPasswordUseCase(
		identityRepo,
		otpRepo,
	)

	identityHandler := identityhttp.NewUserHandler(
		registerUseCase,
		loginUseCase,
		refreshTokenUseCase,
		logoutUseCase,
		cfg.JWTSecret,
		forgotPasswordUseCase,
		verifyResetOTPUseCase,
		resetPasswordUseCase,
	)

	server := httpserver.New()

	server.Router().POST(
		"/api/v1/auth/register",
		identityHandler.Register,
	)

	server.Router().POST(
		"/api/v1/auth/login",
		identityHandler.Login,
	)

	server.Router().POST(
		"/api/v1/auth/refresh",
		identityHandler.RefreshToken,
	)

	server.Router().POST(
		"/api/v1/auth/logout",
		identityHandler.Logout,
	)

	server.Router().POST(
		"/api/v1/auth/forgot-password",
		identityHandler.ForgotPassword,
	)

	server.Router().POST(
		"/api/v1/auth/verify-reset-otp",
		identityHandler.VerifyResetOTP,
	)

	server.Router().POST(
		"/api/v1/auth/reset-password",
		identityHandler.ResetPassword,
	)

	protected := server.Router().Group("/api/v1")
	protected.Use(auth.JWTMiddleware(cfg.JWTSecret))

	protected.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id": c.MustGet("user_id"),
		})
	})

	// Profile routes
	protected.POST("/profile", profileHandler.CreateProfile)
	protected.GET("/profile", profileHandler.GetProfile)
	protected.PUT("/profile", profileHandler.UpdateProfile)

	// Address routes
	protected.POST("/addresses", addressHandler.CreateAddress)
	protected.GET("/addresses", addressHandler.ListAddresses)
	protected.GET("/addresses/:id", addressHandler.GetAddress)
	protected.PUT("/addresses/:id", addressHandler.UpdateAddress)
	protected.DELETE("/addresses/:id", addressHandler.DeleteAddress)

	// orders routes
	protected.POST("/orders", orderHandler.CreateOrder)
	protected.GET("/orders/:id", orderHandler.GetOrder)
	protected.GET("/orders", orderHandler.ListOrders)
	protected.POST("/orders/:id/status", orderHandler.UpdateOrderStatus)
	protected.POST("/orders/:id/cancel", orderHandler.CancelOrder)
	protected.POST("/orders/:id/assign", orderHandler.AssignOrderToRider)
	protected.GET("/rider/orders", orderHandler.ListRiderOrders)
	protected.POST("/rider/orders/:id/status", orderHandler.UpdateRiderOrderStatus)

	// riders route
	protected.POST("/rider", riderHandler.CreateRider)
	protected.GET("/rider", riderHandler.GetRider)
	protected.PUT("/rider", riderHandler.UpdateRider)
	protected.PUT("/rider/status", riderHandler.UpdateRiderStatus)
	protected.POST("/rider/location", locationHandler.UpdateRiderLocation)
	// tracking route
	protected.GET("/tracking/ws", locationWSHandler.Connect)
	protected.GET("/tracking/customer/ws", locationWSHandler.ConnectCustomer)

	server.Router().GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "robotinn-api",
			"env":     cfg.AppEnv,
		})
	})

	log.Printf(
		"RobotInn API running on http://localhost:%s",
		cfg.AppPort,
	)

	if err := server.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}

	log.Println("Server stopped")
}
