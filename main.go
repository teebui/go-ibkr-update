package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/teebui/go-ibkr-ghostfolio/config"
	"github.com/teebui/go-ibkr-ghostfolio/ghostfolio"
	"github.com/teebui/go-ibkr-ghostfolio/handlers"
	"github.com/teebui/go-ibkr-ghostfolio/ibkr"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize clients
	ibkrClient := ibkr.NewClient(
		cfg.IBKR.Host,
		cfg.IBKR.Port,
		cfg.IBKR.ClientID,
		cfg.IBKR.AccountID,
	)

	ghostfolioClient := ghostfolio.NewClient(
		cfg.Ghostfolio.APIURL,
		cfg.Ghostfolio.APIKey,
	)

	// Initialize handler
	handler := handlers.NewHandler(ibkrClient, ghostfolioClient)

	// Setup router
	router := gin.Default()

	// API routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", handler.HealthCheck)
		api.POST("/import/file", handler.ImportFromFile)
		api.POST("/import/ibkr", handler.ImportFromIBKR)
		api.GET("/positions", handler.GetPositions)
	}

	// Start server
	port := cfg.Server.Port
	log.Printf("Hello world. Starting IBKR to Ghostfolio API server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
