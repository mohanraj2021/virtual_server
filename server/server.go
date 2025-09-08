package server

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	database "github.com/virtual_server/database/sqlc"
	"github.com/virtual_server/logger"
	"github.com/virtual_server/token"
	"go.uber.org/zap"
)

type Server struct {
	Router *http.Server
	Store  database.Store
	Logger *zap.Logger
	Maker  token.Maker
}

func NewServer(store database.Store, secreteKey string, q chan bool) *Server {

	logger.InitLogger()
	defer logger.Sync()
	tokenMaker, tErr := token.NewJWTMaker(secreteKey)
	if tErr != nil {
		logger.Log.Error("failed to create token maker", zap.String("error", tErr.Error()))
		os.Exit(1)
	}
	server := &Server{
		Store: store,
		Maker: tokenMaker,
	}
	server.Logger = logger.Log

	var serv *http.Server
	router := gin.New()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	router.GET("/shutdown", func(ctx *gin.Context) {
		q <- true
		ctx.JSON(http.StatusOK, gin.H{
			"message": "server shutting down",
		})
	})

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "no route found",
		})
	})

	// router.go
	router.POST("/start-servers", server.startServers)
	router.POST("/server", server.provisionServer)
	router.GET("/server/:id", server.getServer)
	router.GET("/servers", server.listAllServers)
	router.GET("/servers/:id/logs", server.getServerLogs)
	router.POST("/server/:id/action", server.updateServerState)

	// // Admin routes
	// admin := router.Group("/admin").Use(middleware.AuthMiddleware(tokenMaker))
	// {
	// }

	serv = &http.Server{
		Addr:    fmt.Sprintf(":%s", os.Getenv("PORT")),
		Handler: router,
	}

	server.Router = serv
	return server
}
