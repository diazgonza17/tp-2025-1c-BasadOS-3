package retrier

import (
	"log/slog"
	"time"

	gohttpclient "github.com/bozd4g/go-http-client"
)

// Factory provides convenient methods to create retry-enabled HTTP clients
type Factory struct{}

// NewFactory creates a new retrier factory
func NewFactory() *Factory {
	return &Factory{}
}

// CreateHttpClientWithRetry creates a new HTTP client with retry functionality
func (f *Factory) CreateHttpClientWithRetry(baseURL string, config *RetryConfig) *HttpRetryWrapper {
	client := gohttpclient.New(baseURL)
	retrier := New(config)
	return NewHttpRetryWrapper(client, retrier)
}

// CreateDefaultHttpClientWithRetry creates a new HTTP client with default retry configuration
func (f *Factory) CreateDefaultHttpClientWithRetry(baseURL string) *HttpRetryWrapper {
	return f.CreateHttpClientWithRetry(baseURL, nil)
}

// CreateHttpClientWithRetryForConnections creates an HTTP client optimized for connection issues
func (f *Factory) CreateHttpClientWithRetryForConnections(baseURL string) *HttpRetryWrapper {
	config := &RetryConfig{
		MaxAttempts:     5,
		InitialDelay:    200 * time.Millisecond,
		MaxDelay:        8 * time.Second,
		BackoffMultiple: 2.5,
		EnableJitter:    true,
		Logger:          slog.Default(),
		RetryableErrors: []string{
			"connection refused",
			"timeout",
			"network",
			"EOF",
			"broken pipe",
			"connection reset",
			"no such host",
			"network unreachable",
			"connection timed out",
		},
		NonRetryableErrors: []string{
			"400",
			"401", 
			"403",
			"404",
			"422",
			"not found",
			"unauthorized",
			"forbidden",
			"bad request",
		},
	}
	return f.CreateHttpClientWithRetry(baseURL, config)
}

// WrapExistingClient wraps an existing HTTP client with retry functionality
func (f *Factory) WrapExistingClient(client *gohttpclient.Client, config *RetryConfig) *HttpRetryWrapper {
	retrier := New(config)
	return NewHttpRetryWrapper(client, retrier)
}

// WrapExistingClientWithDefaultRetry wraps an existing HTTP client with default retry configuration
func (f *Factory) WrapExistingClientWithDefaultRetry(client *gohttpclient.Client) *HttpRetryWrapper {
	return f.WrapExistingClient(client, nil)
}

// WrapExistingClientForConnections wraps an existing HTTP client with connection-optimized retry
func (f *Factory) WrapExistingClientForConnections(client *gohttpclient.Client) *HttpRetryWrapper {
	config := &RetryConfig{
		MaxAttempts:     5,
		InitialDelay:    200 * time.Millisecond,
		MaxDelay:        8 * time.Second,
		BackoffMultiple: 2.5,
		EnableJitter:    true,
		Logger:          slog.Default(),
		RetryableErrors: []string{
			"connection refused",
			"timeout", 
			"network",
			"EOF",
			"broken pipe",
			"connection reset",
			"no such host",
			"network unreachable",
			"connection timed out",
		},
		NonRetryableErrors: []string{
			"400",
			"401",
			"403", 
			"404",
			"422",
			"not found",
			"unauthorized",
			"forbidden",
			"bad request",
		},
	}
	return f.WrapExistingClient(client, config)
}
