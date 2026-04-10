package httpClient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is an HTTP client for the Couchbase Capella Management API v4.
type Client struct {
	httpClient *http.Client
	host       string
	orgID      string
	authHeader string
}

// NewClient creates a new Capella API client.
// apiToken is a Bearer token used for authentication.
func NewClient(orgID, apiToken string) *Client {
	const defaultHost = "https://cloudapi.cloud.couchbase.com"

	return &Client{
		httpClient: &http.Client{Timeout: 60 * time.Second},
		host:       defaultHost,
		orgID:      orgID,
		authHeader: "Bearer " + apiToken,
	}
}

func (c *Client) do(method, path string, body any) ([]byte, error) {
	url := c.host + path

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
