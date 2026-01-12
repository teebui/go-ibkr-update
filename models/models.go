package models

import "time"

// Transaction represents a transaction from IBKR
type Transaction struct {
	Symbol      string    `json:"symbol"`
	Date        time.Time `json:"date"`
	Quantity    float64   `json:"quantity"`
	Price       float64   `json:"price"`
	Currency    string    `json:"currency"`
	Type        string    `json:"type"` // BUY, SELL, DIVIDEND, FEE
	Commission  float64   `json:"commission"`
	Description string    `json:"description"`
}

// Position represents a current position from IBKR
type Position struct {
	Symbol       string  `json:"symbol"`
	Quantity     float64 `json:"quantity"`
	AveragePrice float64 `json:"averagePrice"`
	MarketPrice  float64 `json:"marketPrice"`
	MarketValue  float64 `json:"marketValue"`
	Currency     string  `json:"currency"`
}

// GhostfolioActivity represents an activity in Ghostfolio format
type GhostfolioActivity struct {
	AccountID  string  `json:"accountId,omitempty"`
	Currency   string  `json:"currency"`
	DataSource string  `json:"dataSource"`
	Date       string  `json:"date"` // YYYY-MM-DD format
	Fee        float64 `json:"fee"`
	Quantity   float64 `json:"quantity"`
	Symbol     string  `json:"symbol"`
	Type       string  `json:"type"` // BUY, SELL, DIVIDEND
	UnitPrice  float64 `json:"unitPrice"`
}

// ImportRequest represents the request to import data
type ImportRequest struct {
	StartDate string `json:"startDate,omitempty"`
	EndDate   string `json:"endDate,omitempty"`
	AccountID string `json:"accountId,omitempty"`
}

// ImportResponse represents the response after importing
type ImportResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	Imported     int    `json:"imported"`
	Failed       int    `json:"failed"`
	ErrorDetails string `json:"errorDetails,omitempty"`
}
