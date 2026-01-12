package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/teebui/go-ibkr-ghostfolio/ghostfolio"
	"github.com/teebui/go-ibkr-ghostfolio/ibkr"
	"github.com/teebui/go-ibkr-ghostfolio/models"
)

type Handler struct {
	ibkrClient       *ibkr.Client
	ghostfolioClient *ghostfolio.Client
}

func NewHandler(ibkrClient *ibkr.Client, ghostfolioClient *ghostfolio.Client) *Handler {
	return &Handler{
		ibkrClient:       ibkrClient,
		ghostfolioClient: ghostfolioClient,
	}
}

// ImportFromFile handles importing from an IBKR CSV file
func (h *Handler) ImportFromFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	// Open the uploaded file
	uploadedFile, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to open uploaded file: %v", err)})
		return
	}
	defer uploadedFile.Close()

	// Parse transactions from IBKR file
	transactions, err := h.ibkrClient.ParseActivityStatementFromReader(uploadedFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get accountID from form or use default
	accountID := c.PostForm("accountId")
	if accountID == "" {
		accountID = h.ibkrClient.AccountID
	}

	// Convert to Ghostfolio activities
	var activities []models.GhostfolioActivity
	for _, transaction := range transactions {
		activity := ghostfolio.ConvertTransactionToActivity(transaction, accountID)
		activities = append(activities, activity)
	}

	// Import to Ghostfolio
	imported := 0
	failed := 0
	var errorDetails string

	for _, activity := range activities {
		err := h.ghostfolioClient.CreateActivity(activity)
		if err != nil {
			failed++
			errorDetails += err.Error() + "; "
		} else {
			imported++
		}
	}

	response := models.ImportResponse{
		Success:      failed == 0,
		Message:      "Import completed",
		Imported:     imported,
		Failed:       failed,
		ErrorDetails: errorDetails,
	}

	c.JSON(http.StatusOK, response)
}

// ImportFromIBKR handles importing directly from IBKR API
func (h *Handler) ImportFromIBKR(c *gin.Context) {
	var req models.ImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates
	startDate := time.Now().AddDate(0, -1, 0) // Default: 1 month ago
	endDate := time.Now()

	if req.StartDate != "" {
		parsedStart, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid startDate format, use YYYY-MM-DD"})
			return
		}
		startDate = parsedStart
	}

	if req.EndDate != "" {
		parsedEnd, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid endDate format, use YYYY-MM-DD"})
			return
		}
		endDate = parsedEnd
	}

	// Fetch transactions from IBKR
	transactions, err := h.ibkrClient.GetTransactions(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get accountID
	accountID := req.AccountID
	if accountID == "" {
		accountID = h.ibkrClient.AccountID
	}

	// Convert and import
	var activities []models.GhostfolioActivity
	for _, transaction := range transactions {
		activity := ghostfolio.ConvertTransactionToActivity(transaction, accountID)
		activities = append(activities, activity)
	}

	imported := 0
	failed := 0
	var errorDetails string

	for _, activity := range activities {
		err := h.ghostfolioClient.CreateActivity(activity)
		if err != nil {
			failed++
			errorDetails += err.Error() + "; "
		} else {
			imported++
		}
	}

	response := models.ImportResponse{
		Success:      failed == 0,
		Message:      "Import completed",
		Imported:     imported,
		Failed:       failed,
		ErrorDetails: errorDetails,
	}

	c.JSON(http.StatusOK, response)
}

// GetPositions returns current IBKR positions
func (h *Handler) GetPositions(c *gin.Context) {
	positions, err := h.ibkrClient.GetPositions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"positions": positions})
}

// HealthCheck returns the API health status
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"message": "IBKR to Ghostfolio API is running, ready to accept requests.",
	})
}
