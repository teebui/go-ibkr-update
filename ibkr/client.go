package ibkr

import (
	"encoding/csv"
	"fmt"
	"io"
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

// ParseActivityStatementFromReader parses an IBKR Activity Statement from an io.Reader
func (c *Client) ParseActivityStatementFromReader(r io.Reader) ([]models.Transaction, error) {
	reader := csv.NewReader(r)
	return c.parseActivityStatementCSV(reader)
}

// ParseActivityStatement parses an IBKR Activity Statement CSV file
func (c *Client) ParseActivityStatement(filePath string) ([]models.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	return c.parseActivityStatementCSV(reader)
}

func (c *Client) parseActivityStatementCSV(reader *csv.Reader) ([]models.Transaction, error) {
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	var transactions []models.Transaction
	
	// First row is the header
	header := records[0]
	
	// Find column indices
	symbolIdx := findColumnIndex(header, "Symbol")
	dateIdx := findColumnIndex(header, "TradeDate")
	priceIdx := findColumnIndex(header, "TradePrice")
	quantityIdx := findColumnIndex(header, "Quantity")
	currencyIdx := findColumnIndex(header, "CurrencyPrimary")
	buySellIdx := findColumnIndex(header, "Buy/Sell")
	commissionIdx := findColumnIndex(header, "IBCommission")
	
	if symbolIdx == -1 || dateIdx == -1 || priceIdx == -1 || quantityIdx == -1 {
		return nil, fmt.Errorf("CSV missing required columns (Symbol, TradeDate, TradePrice, or Quantity)")
	}

	// Parse data rows
	for i := 1; i < len(records); i++ {
		record := records[i]
		if len(record) == 0 || record[0] == "" {
			continue
		}

		transaction, err := parseTradeRecordWithIndices(record, symbolIdx, dateIdx, priceIdx, quantityIdx, currencyIdx, buySellIdx, commissionIdx)
		if err != nil {
			continue // Skip invalid records
		}
		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func findColumnIndex(header []string, columnName string) int {
	for i, col := range header {
		if strings.TrimSpace(col) == columnName {
			return i
		}
	}
	return -1
}

func parseTradeRecordWithIndices(record []string, symbolIdx, dateIdx, priceIdx, quantityIdx, currencyIdx, buySellIdx, commissionIdx int) (models.Transaction, error) {
	// Parse date
	dateStr := strings.TrimSpace(record[dateIdx])
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return models.Transaction{}, fmt.Errorf("invalid date format: %s", dateStr)
	}

	// Parse quantity
	quantity, err := strconv.ParseFloat(strings.TrimSpace(record[quantityIdx]), 64)
	if err != nil {
		return models.Transaction{}, fmt.Errorf("invalid quantity: %w", err)
	}

	// Parse price
	price, err := strconv.ParseFloat(strings.TrimSpace(record[priceIdx]), 64)
	if err != nil {
		return models.Transaction{}, fmt.Errorf("invalid price: %w", err)
	}

	// Parse commission (if available)
	commission := 0.0
	if commissionIdx != -1 && commissionIdx < len(record) {
		commStr := strings.TrimSpace(record[commissionIdx])
		if commStr != "" {
			commission, _ = strconv.ParseFloat(commStr, 64)
			commission = -commission // IBKR shows commission as negative, we want positive
		}
	}

	// Determine currency
	currency := "USD"
	if currencyIdx != -1 && currencyIdx < len(record) {
		currency = strings.TrimSpace(record[currencyIdx])
	}

	// Determine transaction type from Buy/Sell column or quantity sign
	transactionType := "BUY"
	if buySellIdx != -1 && buySellIdx < len(record) {
		buySell := strings.ToUpper(strings.TrimSpace(record[buySellIdx]))
		if buySell == "SELL" {
			transactionType = "SELL"
		}
	} else if quantity < 0 {
		transactionType = "SELL"
		quantity = -quantity // Make positive
	}

	return models.Transaction{
		Symbol:      strings.TrimSpace(record[symbolIdx]),
		Date:        date,
		Quantity:    quantity,
		Price:       price,
		Currency:    currency,
		Type:        transactionType,
		Commission:  commission,
		Description: fmt.Sprintf("Trade from IBKR"),
	}, nil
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
