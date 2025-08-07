// main.go (updated with Clerk integration)
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/clerkinc/clerk-sdk-go/clerk"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

func main() {
	// Initialize Clerk client
	clerkSecretKey := getEnv("CLERK_SECRET_KEY", "")
	if clerkSecretKey == "" {
		log.Fatal("CLERK_SECRET_KEY is required")
	}

	clerkClient, err := clerk.NewClient(clerkSecretKey)
	if err != nil {
		log.Fatal("Failed to initialize Clerk client:", err)
	}

	// Initialize database
	db, err := InitDatabase()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})

	// Initialize services
	anilistClient := NewAnilistClient()
	cacheService := NewCacheService(rdb)
	userService := NewUserService(db)
	scheduleService := NewScheduleService(anilistClient, cacheService, userService)

	// Start the cache refresh routine
	go scheduleService.StartDailyCacheRefresh(context.Background())

	// Setup router
	router := setupRouter(scheduleService, userService, clerkClient)

	// Start server
	srv := &http.Server{
		Addr:    ":" + getEnv("PORT", "8080"),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
}

func setupRouter(scheduleService *ScheduleService, userService *UserService, clerkClient clerk.Client) *gin.Engine {
	router := gin.Default()

	// Add CORS middleware if needed for your frontend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", getEnv("FRONTEND_URL", "*"))
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Public endpoints
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Protected endpoints
	protected := router.Group("/")

	// Use development middleware if in development mode
	if getEnv("ENVIRONMENT", "production") == "development" {
		log.Println("Running in development mode - using DevAuthMiddleware")
		protected.Use(DevAuthMiddleware())
	} else {
		log.Println("Running in production mode - using ClerkAuthMiddleware")
		protected.Use(ClerkAuthMiddleware(clerkClient))
	}

	// Schedule endpoints
	protected.GET("/schedule", func(c *gin.Context) {
		userID := c.GetString("userID")
		schedule, err := scheduleService.GetPersonalizedSchedule(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, schedule)
	})

	// User preference endpoints
	protected.GET("/user/shows", func(c *gin.Context) {
		userID := c.GetString("userID")
		shows, err := userService.GetSavedShows(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"shows": shows})
	})

	protected.POST("/user/shows/:showId", func(c *gin.Context) {
		userID := c.GetString("userID")
		showID, err := strconv.Atoi(c.Param("showId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid show ID"})
			return
		}

		if err := userService.SaveShow(c.Request.Context(), userID, showID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Show saved successfully"})
	})

	protected.DELETE("/user/shows/:showId", func(c *gin.Context) {
		userID := c.GetString("userID")
		showID, err := strconv.Atoi(c.Param("showId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid show ID"})
			return
		}

		if err := userService.RemoveShow(c.Request.Context(), userID, showID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Show removed successfully"})
	})

	protected.POST("/user/shows/bulk", func(c *gin.Context) {
		userID := c.GetString("userID")
		var request struct {
			ShowIDs []int `json:"showIds"`
		}

		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		if err := userService.BulkSaveShows(c.Request.Context(), userID, request.ShowIDs); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Shows saved successfully"})
	})

	protected.GET("/user/preferences", func(c *gin.Context) {
		userID := c.GetString("userID")
		settings, err := userService.GetPreferenceSettings(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, settings)
	})

	protected.PUT("/user/preferences", func(c *gin.Context) {
		userID := c.GetString("userID")
		var settings UserPreferenceSettings
		if err := c.ShouldBindJSON(&settings); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		if err := userService.UpdatePreferenceSettings(c.Request.Context(), userID, &settings); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Preferences updated successfully"})
	})

	protected.GET("/user/stats", func(c *gin.Context) {
		userID := c.GetString("userID")
		stats, err := userService.GetUserStats(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, stats)
	})

	// Admin endpoints (you might want to add admin check here)
	router.POST("/cache/refresh", func(c *gin.Context) {
		// Add admin authentication check here
		err := scheduleService.RefreshCache(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Cache refreshed successfully"})
	})

	return router
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
