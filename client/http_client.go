package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type HTTPClient struct {
	BaseUrl string
	Client  *http.Client
}

func New(baseUrl string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		BaseUrl: baseUrl,
		Client: &http.Client{
			Timeout: timeout,
		},
	}
}

func Get[T any](client *HTTPClient, ctx context.Context, path string) (T, error) {
	var result T
	url := client.BaseUrl + path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result, fmt.Errorf("create request failed: %w", err)
	}

	resp, err := client.Client.Do(req)
	if err != nil {
		return result, fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, &ApiError{StatusCode: resp.StatusCode, URL: url}
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("decode failed: %w", err)
	}

	return result, nil
}
