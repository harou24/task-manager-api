package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-manager-api/internal/db"
	"task-manager-api/internal/handlers"
	"task-manager-api/internal/middleware"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load environment variables based on ENV
	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}
	envFile := ".env.dev"
	if env == "production" {
		envFile = ".env.prod"
	}
	if err := godotenv.Load(envFile); err != nil {
		log.Warn().Err(err).Msgf("Failed to load %s file, falling back to system environment variables", envFile)
	}

	// Configure logging
	logLevel, err := zerolog.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil || logLevel == zerolog.NoLevel {
		logLevel = zerolog.DebugLevel // Default to debug if invalid
	}
	zerolog.SetGlobalLevel(logLevel)
	logFormat := os.Getenv("LOG_FORMAT")
	if logFormat == "json" {
		log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
	} else {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// Construct database DSN
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")
	if dbHost == "" || dbPort == "" || dbUser == "" || dbName == "" {
		log.Fatal().Msg("Missing required database environment variables: DB_HOST, DB_PORT, DB_USER, DB_NAME")
	}
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser, dbPassword, dbHost, dbPort, dbName, dbSSLMode)
	log.Info().Msgf("Attempting to connect to database with DSN: postgres://%s:****@%s:%s/%s?sslmode=%s",
		dbUser, dbHost, dbPort, dbName, dbSSLMode)

	// Attempt to connect to database with retries
	var sqlDB *sql.DB
	for i := 0; i < 5; i++ {
		sqlDB, err = sql.Open("pgx", dsn)
		if err != nil {
			log.Error().Err(err).Msgf("Failed to open database connection (attempt %d/5)", i+1)
			time.Sleep(2 * time.Second)
			continue
		}
		err = sqlDB.Ping()
		if err != nil {
			log.Error().Err(err).Msgf("Failed to ping database (attempt %d/5)", i+1)
			sqlDB.Close()
			time.Sleep(2 * time.Second)
			continue
		}
		log.Info().Msg("Successfully connected to database")
		break
	}
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database after retries")
	}
	defer sqlDB.Close()

	dbStore := db.NewStore(sqlDB)

	// Set up Gin router
	r := gin.Default()
	r.Use(middleware.Logger())
	api := r.Group("/api")
	{
		api.POST("/login", handlers.Login(dbStore))
		auth := api.Group("")
		auth.Use(middleware.Auth())
		{
			auth.POST("/tasks", middleware.RequireRole("admin"), handlers.CreateTask(dbStore))
			auth.GET("/tasks/request", middleware.RequireRole("admin", "worker"), handlers.RequestTasks(dbStore))
			auth.POST("/tasks/:id/complete", middleware.RequireRole("admin", "worker"), handlers.CompleteTask(dbStore))
			auth.POST("/tasks/:id/validate", middleware.RequireRole("admin"), handlers.ValidateTask(dbStore))
			auth.GET("/tasks", handlers.ListTasks(dbStore))
			auth.GET("/assignment-plan", middleware.RequireRole("admin"), handlers.GetAssignmentPlan(dbStore))
		}
	}

	// Configure server address
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	addr := fmt.Sprintf("%s:%s", host, port)
	if addr == ":" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// Start server
	go func() {
		log.Info().Msgf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Handle graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced shutdown")
	}
	log.Info().Msg("Server exited")
}
