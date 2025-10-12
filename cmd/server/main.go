package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nguyenanhtungdev/golang-library/config"
	"github.com/nguyenanhtungdev/golang-library/database"
	"github.com/nguyentung/be/internal/controller"
	"github.com/nguyentung/be/internal/middleware"
	"github.com/nguyentung/be/internal/repository"
	"github.com/nguyentung/be/internal/service"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg := config.Load()
	setupLogger(cfg.LogLevel)

	db, err := database.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// Initialize repositories
	roleRepo := repository.NewRoleRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	// roleService := service.NewRoleService(roleRepo)
	accountService := service.NewAccountService(accountRepo, roleRepo)
	userService := service.NewUserService(userRepo)

	jwtExpiration, _ := time.ParseDuration(cfg.JWTExpiration)
	jwtMiddleware := middleware.NewJWTMiddleware(cfg.JWTSecret)

	// Initialize controllers
	userController := controller.NewUserController(userService, accountService)
	authController := controller.NewAuthController(accountService, userService, jwtMiddleware, jwtExpiration)

	router := setupRouter(cfg)

	router.Use(middleware.Logger())
	router.Use(middleware.CORS())
	router.Use(middleware.ErrorHandler())

	setupRoutes(router, userController, authController, jwtMiddleware)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	//Check if port from config is set
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		log.Info().Str("port", cfg.ServerPort).Msg("Server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited")
}

func setupLogger(level string) {
	zerolog.TimeFieldFormat = time.RFC3339

	switch level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	if level == "debug" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}
}

func setupRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	router := gin.New()
	return router
}

func setupRoutes(router *gin.Engine, userController *controller.UserController, authController *controller.AuthController, jwtMiddleware *middleware.JWTMiddleware) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.GET("/me", jwtMiddleware.AuthRequired(), authController.Me)
		}

		protectedUsers := api.Group("/user")
		protectedUsers.Use(jwtMiddleware.AuthRequired())
		{
			protectedUsers.GET("", userController.GetUsers)
			protectedUsers.POST("", userController.CreateUser)
			protectedUsers.GET("/:id", userController.GetUser)
			protectedUsers.PUT("/:id", userController.UpdateUser)
			protectedUsers.DELETE("/:id", userController.DeleteUser)
		}
	}
}
