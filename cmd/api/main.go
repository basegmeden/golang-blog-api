package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang-blog-api/configs"
	"golang-blog-api/internal/auth"
	"golang-blog-api/internal/blog"
	"golang-blog-api/internal/common"
	"golang-blog-api/internal/user"
	"golang-blog-api/pkg/database"
	"golang-blog-api/pkg/middleware"
	"golang-blog-api/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	config := configs.LoadConfig()

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(config.JWT.Secret, 24*time.Hour)

	// Initialize database connection
	db, err := database.NewPostgresConnection(config)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	ctx := context.Background()
	if err := runMigrations(db.GetDB()); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Initialize repositories
	userRepo := user.NewRepository(db.GetDB())
	blogRepo := blog.NewRepository(db.GetDB())

	// Initialize services
	userService := user.NewService(userRepo)
	blogService := blog.NewService(blogRepo)
	authService := auth.NewService(userRepo, jwtManager)

	// Initialize handlers
	userHandler := user.NewHandler(userService)
	blogHandler := blog.NewHandler(blogService)
	authHandler := auth.NewHandler(authService)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now(),
		})
	})

	// Register routes
	authHandler.RegisterRoutes(app)
	userHandler.RegisterRoutes(app)
	blogHandler.RegisterRoutes(app, authMiddleware)

	// Protected routes
	protected := app.Group("/api/protected")
	protected.Use(authMiddleware.Authenticate())

	// Add protected routes here if needed
	protected.Get("/profile", func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(int64)
		username := c.Locals("username").(string)
		role := c.Locals("role").(string)

		return c.JSON(fiber.Map{
			"user_id":  userID,
			"username": username,
			"role":     role,
		})
	})

	// Start server
	go func() {
		addr := fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port)
		log.Printf("Starting server on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// runMigrations runs database migrations using GORM
func runMigrations(db *gorm.DB) error {
	// Import models to register them with GORM
	// This will automatically create tables if they don't exist
	err := db.AutoMigrate(
		&common.User{},
		&common.Blog{},
	)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}
