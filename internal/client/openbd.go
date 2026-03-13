package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURL = "https://api.openbd.jp/v1"

// Client handles requests to the OpenBD API.
type Client struct {
	HTTP *http.Client
}

// New constructs a Client with the given timeout.
func New(timeout time.Duration) *Client {
	return &Client{
		HTTP: &http.Client{Timeout: timeout},
	}
}

// GetBooks retrieves bibliographic information for one or more ISBNs.
// Returns JSON array — null elements for ISBNs not found.
func (c *Client) GetBooks(isbns []string) (json.RawMessage, error) {
	params := url.Values{}
	params.Set("isbn", strings.Join(isbns, ","))
	return c.get("/get", params)
}

// GetCoverage returns all ISBNs covered in the database.
func (c *Client) GetCoverage() (json.RawMessage, error) {
	return c.get("/coverage", nil)
}

// GetSchema returns the JSON schema for the /get response.
func (c *Client) GetSchema() (json.RawMessage, error) {
	return c.get("/schema", nil)
}

func (c *Client) get(path string, params url.Values) (json.RawMessage, error) {
	u := baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, &APIError{StatusCode: 0, Message: fmt.Sprintf("build request: %v", err)}
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, &APIError{StatusCode: 0, Message: fmt.Sprintf("network error: %v", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, &APIError{StatusCode: resp.StatusCode, Message: string(bodyBytes)}
	}

	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return raw, nil
}

// APIError is returned on non-OK HTTP responses.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("API error (HTTP %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("API error (HTTP %d)", e.StatusCode)
}
