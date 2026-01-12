package ghostfolio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/teebui/go-ibkr-ghostfolio/models"
)

type Client struct {
	APIURL string
	APIKey string
	client *http.Client
}

func NewClient(apiURL, apiKey string) *Client {
	return &Client{
		APIURL: apiURL,
		APIKey: apiKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ImportActivities imports activities into Ghostfolio
func (c *Client) ImportActivities(activities []models.GhostfolioActivity) error {
	url := fmt.Sprintf("%s/api/v1/import", c.APIURL)

	payload := map[string]interface{}{
		"activities": activities,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal activities: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("import failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// CreateActivity creates a single activity in Ghostfolio
func (c *Client) CreateActivity(activity models.GhostfolioActivity) error {
	url := fmt.Sprintf("%s/api/v1/order", c.APIURL)

	jsonData, err := json.Marshal(activity)
	if err != nil {
		return fmt.Errorf("failed to marshal activity: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create activity failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// ConvertTransactionToActivity converts an IBKR transaction to Ghostfolio activity
func ConvertTransactionToActivity(transaction models.Transaction, accountID string) models.GhostfolioActivity {
	return models.GhostfolioActivity{
		AccountID:  accountID,
		Currency:   transaction.Currency,
		DataSource: "YAHOO", // Default data source, can be changed based on symbol
		Date:       transaction.Date.Format("2006-01-02"),
		Fee:        transaction.Commission,
		Quantity:   transaction.Quantity,
		Symbol:     transaction.Symbol,
		Type:       transaction.Type,
		UnitPrice:  transaction.Price,
	}
}
