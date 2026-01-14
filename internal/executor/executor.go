package executor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/credifranco/d/hyperlane-tester/internal/parser"
)

// Result represents the result of an HTTP request execution
type Result struct {
	StatusCode   int
	ResponseTime time.Duration
	ResponseBody string
	Error        error
}

// ExecuteRequest sends an HTTP request and measures its execution time
func ExecuteRequest(ctx context.Context, reqData *parser.RequestData) (*Result, error) {
	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, reqData.Method, reqData.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for key, value := range reqData.Headers {
		req.Header.Set(key, value)
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Execute request and measure time
	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil {
		return &Result{
			Error:        err,
			ResponseTime: duration,
		}, nil
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Result{
			StatusCode:   resp.StatusCode,
			ResponseTime: duration,
			Error:        fmt.Errorf("failed to read response body: %w", err),
		}, nil
	}

	// Create result with status code and body
	result := &Result{
		StatusCode:   resp.StatusCode,
		ResponseTime: duration,
		ResponseBody: string(body),
	}

	// Add error if status code is not 2xx
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		result.Error = fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return result, nil
}
