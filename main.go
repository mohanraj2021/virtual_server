package main

import (
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	database "github.com/virtual_server/database/sqlc"
	idlereaper "github.com/virtual_server/idle_reaper"
	"github.com/virtual_server/logger"
	"github.com/virtual_server/server"
	customValidator "github.com/virtual_server/validator"
	"go.uber.org/zap"
)

func main() {
	q := make(chan bool)
	ctx := context.Background()
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Register your custom validation
		_ = v.RegisterValidation("region", customValidator.RegionValidator)
		_ = v.RegisterValidation("type", customValidator.TypeValidator)
	}

	if envErr := godotenv.Load(".env"); envErr != nil {
		logger.Error("failed to load .env file", zap.String("error", envErr.Error()))
		os.Exit(1)
		return
	}

	DbSchema := os.Getenv("DB_SCHEMA")
	SecreteKey := os.Getenv("SECRETE_KEY")
	// Port := os.Getenv("PORT")

	pool, connErr := pgxpool.New(context.Background(), DbSchema)

	if connErr != nil {
		logger.Error("failed to connect to database", zap.String("error", connErr.Error()))
		os.Exit(1)
		return
	}
	store := database.NewSQLStore(pool)

	server := server.NewServer(store, SecreteKey, q)
	go func() {
		if err := server.Router.ListenAndServe(); err != nil {
			logger.Error("server listen and serve", zap.String("error", err.Error()))
		}
	}()

	reaper := idlereaper.New(store)
	reaper.Reap(ctx)

	quit := <-q
	if quit {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Router.Shutdown(ctx); err != nil {
			logger.Error("server shutdown", zap.String("error", err.Error()))
		}
	}

}
