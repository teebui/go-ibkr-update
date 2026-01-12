package ibkr

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/teebui/go-ibkr-ghostfolio/models"
)

type Client struct {
	Host      string
	Port      int
	ClientID  int
	AccountID string
}

func NewClient(host string, port, clientID int, accountID string) *Client {
	return &Client{
		Host:      host,
		Port:      port,
		ClientID:  clientID,
		AccountID: accountID,
	}
}

// GetTransactions fetches transactions from IBKR
// Note: In production, this would use IBKR's TWS API or Flex Query API
// For now, we'll provide a CSV parser for IBKR's Activity Statement
func (c *Client) GetTransactions(startDate, endDate time.Time) ([]models.Transaction, error) {
	// TODO: Implement actual IBKR API connection
	// This is a placeholder that would read from IBKR's API
	// You can use the ibapi Go library or parse Flex Query reports
	
	return []models.Transaction{}, fmt.Errorf("IBKR API connection not yet implemented. Please use ParseFlexQuery or ParseActivityStatement")
}

// ParseActivityStatement parses an IBKR Activity Statement CSV file
func (c *Client) ParseActivityStatement(filePath string) ([]models.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	var transactions []models.Transaction
	inTradesSection := false
	headerIdx := -1

	for i, record := range records {
		// Look for the Trades section
		if len(record) > 0 && strings.Contains(record[0], "Trades") {
			inTradesSection = true
			continue
		}

		// Find header row
		if inTradesSection && headerIdx == -1 {
			if len(record) > 0 && (strings.Contains(record[0], "Symbol") || strings.Contains(record[0], "DataDiscriminator")) {
				headerIdx = i
				continue
			}
		}

		// Parse transaction rows
		if inTradesSection && headerIdx != -1 && i > headerIdx {
			if len(record) == 0 || record[0] == "" {
				inTradesSection = false
				continue
			}

			transaction, err := parseTradeRecord(record)
			if err != nil {
				continue // Skip invalid records
			}
			transactions = append(transactions, transaction)
		}
	}

	return transactions, nil
}

func parseTradeRecord(record []string) (models.Transaction, error) {
	if len(record) < 10 {
		return models.Transaction{}, fmt.Errorf("invalid record length")
	}

	// Typical IBKR CSV format (may vary):
	// DataDiscriminator, Symbol, Date/Time, Quantity, Price, Amount, Currency, etc.
	
	// Parse date
	dateStr := strings.TrimSpace(record[2])
	date, err := time.Parse("2006-01-02, 15:04:05", dateStr)
	if err != nil {
		// Try alternative format
		date, err = time.Parse("2006-01-02", strings.Split(dateStr, ",")[0])
		if err != nil {
			return models.Transaction{}, fmt.Errorf("invalid date format: %s", dateStr)
		}
	}

	// Parse quantity
	quantity, err := strconv.ParseFloat(strings.TrimSpace(record[3]), 64)
	if err != nil {
		return models.Transaction{}, fmt.Errorf("invalid quantity: %w", err)
	}

	// Parse price
	price, err := strconv.ParseFloat(strings.TrimSpace(record[4]), 64)
	if err != nil {
		return models.Transaction{}, fmt.Errorf("invalid price: %w", err)
	}

	// Parse commission (if available)
	commission := 0.0
	if len(record) > 8 {
		commission, _ = strconv.ParseFloat(strings.TrimSpace(record[8]), 64)
	}

	// Determine transaction type
	transactionType := "BUY"
	if quantity < 0 {
		transactionType = "SELL"
		quantity = -quantity // Make positive
	}

	return models.Transaction{
		Symbol:      strings.TrimSpace(record[1]),
		Date:        date,
		Quantity:    quantity,
		Price:       price,
		Currency:    strings.TrimSpace(record[6]),
		Type:        transactionType,
		Commission:  commission,
		Description: fmt.Sprintf("Trade from IBKR"),
	}, nil
}

// GetPositions fetches current positions from IBKR
func (c *Client) GetPositions() ([]models.Position, error) {
	// TODO: Implement actual IBKR API connection
	return []models.Position{}, fmt.Errorf("IBKR API connection not yet implemented")
}
