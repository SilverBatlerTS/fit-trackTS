package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fittrack/api/internal/config"
	"github.com/fittrack/api/internal/handler"
	"github.com/fittrack/api/internal/middleware"
	"github.com/fittrack/api/internal/repository"
	"github.com/fittrack/api/internal/service"
	"github.com/fittrack/api/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set Gin mode
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect to PostgreSQL
	dbPool, err := pgxpool.New(context.Background(), cfg.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	// Test database connection
	if err := dbPool.Ping(context.Background()); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	// Connect to Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.GetRedisAddr(),
	})
	defer redisClient.Close()

	// Test Redis connection
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v (rate limiting will be disabled)", err)
		redisClient = nil // Disable rate limiting if Redis is unavailable
	} else {
		log.Println("Connected to Redis")
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(dbPool)
	activityRepo := repository.NewActivityRepository(dbPool)
	routingRepo := repository.NewRoutingRepository(dbPool)
	refreshTokenRepo := repository.NewRefreshTokenRepository(dbPool)

	// Initialize JWT manager
	jwtMgr := jwt.NewManager(
		cfg.JWTSecret,
		cfg.JWTRefreshSecret,
		cfg.JWTAccessExpiry,
		cfg.JWTRefreshExpiry,
	)

	// Initialize services
	authService := service.NewAuthService(userRepo, jwtMgr, refreshTokenRepo)
	activityService := service.NewActivityService(activityRepo, cfg.UploadDir)
	mapMatchingService := service.NewMapMatchingService(routingRepo)
	routingService := service.NewRoutingService(dbPool, routingRepo, mapMatchingService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	activityHandler := handler.NewActivityHandler(activityService)
	heatmapHandler := handler.NewHeatmapHandler(mapMatchingService, redisClient)
	routingHandler := handler.NewRoutingHandler(routingService)

	// Setup router
	router := gin.New()

	// Global middleware
	router.Use(middleware.Recovery())
	router.Use(gin.Logger())

	// CORS middleware
	router.Use(middleware.CORS(cfg.CORSOrigin))

	// Rate limiting middleware (if Redis is available)
	if redisClient != nil {
		rateLimiter := middleware.NewRateLimiter(redisClient)
		router.Use(rateLimiter.RateLimit(100, time.Minute)) // 100 requests per minute per IP
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "fittrack-api",
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
		}

		// Heatmap routes (public - no authentication required)
		heatmap := api.Group("/heatmap")
		{
			heatmap.GET("/tiles", heatmapHandler.GetHeatmapTiles)
			heatmap.GET("/mvt/:z/:x/:y", heatmapHandler.GetHeatmapMVTTile)
			heatmap.GET("/hot-edges", heatmapHandler.GetHotEdges)
			heatmap.GET("/stats", heatmapHandler.GetGlobalStats)
			heatmap.POST("/debug/generate-test-data", heatmapHandler.DebugGenerateTestData) // Debug endpoint
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.Auth(jwtMgr))
		{
			// User profile
			protected.GET("/me", func(c *gin.Context) {
				userID := c.GetString("user_id")
				username := c.GetString("username")
				c.JSON(http.StatusOK, gin.H{
					"user_id":  userID,
					"username": username,
				})
			})

			// Activities
			activities := protected.Group("/activities")
			{
				activities.POST("/upload", activityHandler.Upload)
				activities.GET("", activityHandler.List)
				activities.GET("/:id", activityHandler.Get)
				activities.GET("/:id/geometry", activityHandler.GetGeometry)
			}

			// Routes
			routes := protected.Group("/routes")
			{
				routes.POST("", routingHandler.FindRoute)
				routes.PUT("/:id", routingHandler.OptimizeRoute)
				routes.GET("/:id", routingHandler.GetRouteDetails)
			}
		}
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
