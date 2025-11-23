package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/sborsh1kmusora/pr-assign-service/internal/api/pr/create"
	"github.com/sborsh1kmusora/pr-assign-service/internal/api/pr/merge"
	"github.com/sborsh1kmusora/pr-assign-service/internal/api/pr/reassign"
	"github.com/sborsh1kmusora/pr-assign-service/internal/api/team/add"
	"github.com/sborsh1kmusora/pr-assign-service/internal/api/team/get"
	getReview "github.com/sborsh1kmusora/pr-assign-service/internal/api/user/get_review"
	setIsActive "github.com/sborsh1kmusora/pr-assign-service/internal/api/user/set_is_active"
	prRepo "github.com/sborsh1kmusora/pr-assign-service/internal/repository/pr"
	teamRepo "github.com/sborsh1kmusora/pr-assign-service/internal/repository/team"
	userRepo "github.com/sborsh1kmusora/pr-assign-service/internal/repository/user"
	prServ "github.com/sborsh1kmusora/pr-assign-service/internal/service/pr"
	teamServ "github.com/sborsh1kmusora/pr-assign-service/internal/service/team"
	userServ "github.com/sborsh1kmusora/pr-assign-service/internal/service/user"
)

const (
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 5 * time.Second
)

func main() {
	ctx := context.Background()

	log := slog.New(
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
	)

	if err := godotenv.Load(".env"); err != nil {
		log.Error("failed to load .env file", slog.String("error", err.Error()))
		return
	}

	pool, err := pgxpool.New(ctx, os.Getenv("DB_URI"))
	if err != nil {
		log.Error("failed to connect to database", slog.String("error", err.Error()))
		return
	}
	defer pool.Close()

	if err = pool.Ping(ctx); err != nil {
		log.Error("failed to ping database", slog.String("error", err.Error()))
		return
	}

	teamRepository := teamRepo.New(pool)
	userRepository := userRepo.New(pool)
	prRepository := prRepo.New(pool)

	userService := userServ.New(userRepository)
	teamService := teamServ.New(teamRepository)
	prService := prServ.New(prRepository, userRepository, teamRepository)

	g := gin.New()

	g.Use(gin.Recovery())

	teamGroup := g.Group("/team")
	{
		teamGroup.POST("/add", add.New(ctx, log, teamService))
		teamGroup.GET("/get", get.New(ctx, log, teamService))
	}

	userGroup := g.Group("/users")
	{
		userGroup.POST("/setIsActive", setIsActive.New(ctx, log, userService))
		userGroup.GET("/getReview", getReview.New(ctx, log, prService))
	}

	prGroup := g.Group("/pullRequest")
	{
		prGroup.POST("/create", create.New(ctx, log, prService))
		prGroup.POST("/merge", merge.New(ctx, log, prService))
		prGroup.POST("/reassign", reassign.New(ctx, log, prService))
	}

	server := &http.Server{
		Addr:              serverAddr(),
		Handler:           g,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		log.Info("server is running on address", slog.String("address", server.Addr))

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Info("failed to run server", slog.String("error", err.Error()))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Info("failed to stop server", slog.String("error", err.Error()))
	}

	log.Info("server stopped gracefully")
}

func serverAddr() string {
	return net.JoinHostPort(os.Getenv("SERVER_HOST"), os.Getenv("SERVER_PORT"))
}
