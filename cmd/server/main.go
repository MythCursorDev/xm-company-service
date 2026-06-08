package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MythCursorDev/xm-company-service/internal/auth"
	"github.com/MythCursorDev/xm-company-service/internal/company"
	"github.com/MythCursorDev/xm-company-service/internal/config"
	"github.com/MythCursorDev/xm-company-service/internal/database"
	"github.com/MythCursorDev/xm-company-service/internal/events"
	"github.com/MythCursorDev/xm-company-service/internal/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	tokenService, err := auth.NewTokenService(cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	eventLogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	eventProducer := events.NewLoggingProducer(eventLogger)

	repo := company.NewRepository(db)
	svc := company.NewService(repo, eventProducer)
	companyHandler := company.NewHandler(svc)
	authHandler := auth.NewHandler(tokenService, cfg.AuthUsername, cfg.AuthPassword)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "XM Company Service is running"})
	})
	router.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authHandler.RegisterRoutes(router)
	companyHandler.RegisterRoutes(router, middleware.JWTAuth(tokenService))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
