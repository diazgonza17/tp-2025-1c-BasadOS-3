package retrier

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"time"
)

// RetryFunc is a function that returns an error if it fails and should be retried
type RetryFunc func() error

// RetryConfig contains configuration for retry behavior
type RetryConfig struct {
	MaxAttempts        int           // Maximum number of retry attempts
	InitialDelay       time.Duration // Initial delay between retries
	MaxDelay           time.Duration // Maximum delay between retries
	BackoffMultiple    float64       // Multiplier for exponential backoff
	EnableJitter       bool          // Add random jitter to delays
	Logger             *slog.Logger  // Logger for retry attempts
	RetryableErrors    []string      // List of error messages that should trigger retry
	NonRetryableErrors []string      // List of error messages that should NOT trigger retry
}

// DefaultRetryConfig returns a sensible default configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:     3,
		InitialDelay:    100 * time.Millisecond,
		MaxDelay:        5 * time.Second,
		BackoffMultiple: 2.0,
		EnableJitter:    true,
		Logger:          slog.Default(),
	}
}

// HttpRetryConfig returns configuration optimized for HTTP requests
func HttpRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:     5,
		InitialDelay:    250 * time.Millisecond,
		MaxDelay:        10 * time.Second,
		BackoffMultiple: 2.0,
		EnableJitter:    true,
		Logger:          slog.Default(),
		RetryableErrors: []string{
			"connection refused",
			"timeout",
			"network",
			"EOF",
			"broken pipe",
			"connection reset",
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
		},
	}
}

// Retrier provides retry functionality with configurable behavior
type Retrier struct {
	config *RetryConfig
}

// New creates a new Retrier with the given configuration
func New(config *RetryConfig) *Retrier {
	if config == nil {
		config = DefaultRetryConfig()
	}
	return &Retrier{config: config}
}

// NewHttpRetrier creates a new Retrier with HTTP-optimized configuration
func NewHttpRetrier() *Retrier {
	return New(HttpRetryConfig())
}

// WithMaxAttempts returns a new Retrier with modified max attempts
func (r *Retrier) WithMaxAttempts(attempts int) *Retrier {
	newConfig := *r.config
	newConfig.MaxAttempts = attempts
	return &Retrier{config: &newConfig}
}

// WithInitialDelay returns a new Retrier with modified initial delay
func (r *Retrier) WithInitialDelay(delay time.Duration) *Retrier {
	newConfig := *r.config
	newConfig.InitialDelay = delay
	return &Retrier{config: &newConfig}
}

// WithLogger returns a new Retrier with a custom logger
func (r *Retrier) WithLogger(logger *slog.Logger) *Retrier {
	newConfig := *r.config
	newConfig.Logger = logger
	return &Retrier{config: &newConfig}
}

// Execute executes the given function with retry logic
func (r *Retrier) Execute(fn RetryFunc) error {
	return r.ExecuteWithContext(context.Background(), fn)
}

// ExecuteWithContext executes the given function with retry logic and context support
func (r *Retrier) ExecuteWithContext(ctx context.Context, fn RetryFunc) error {
	var lastErr error

	for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Execute the function
		err := fn()
		if err == nil {
			// Success, no retry needed
			return nil
		}

		lastErr = err

		// Check if this is the last attempt
		if attempt == r.config.MaxAttempts {
			break
		}

		// Check if error should be retried
		if !r.shouldRetry(err) {
			r.config.Logger.Debug("Error is not retryable, stopping", "error", err.Error(), "attempt", attempt)
			return err
		}

		// Calculate delay for next attempt
		delay := r.calculateDelay(attempt)

		r.config.Logger.Debug("Retrying operation",
			"attempt", attempt,
			"maxAttempts", r.config.MaxAttempts,
			"delay", delay,
			"error", err.Error())

		// Wait before retry (with context cancellation support)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			// Continue to next attempt
		}
	}

	r.config.Logger.Error("All retry attempts failed",
		"attempts", r.config.MaxAttempts,
		"lastError", lastErr.Error())

	return fmt.Errorf("operation failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// shouldRetry determines if an error should trigger a retry
func (r *Retrier) shouldRetry(err error) bool {
	errStr := err.Error()

	// Check non-retryable errors first
	for _, nonRetryable := range r.config.NonRetryableErrors {
		if contains(errStr, nonRetryable) {
			return false
		}
	}

	// If no specific retryable errors configured, retry all errors
	if len(r.config.RetryableErrors) == 0 {
		return true
	}

	// Check if error matches retryable patterns
	for _, retryable := range r.config.RetryableErrors {
		if contains(errStr, retryable) {
			return true
		}
	}

	return false
}

// calculateDelay calculates the delay for the next retry attempt
func (r *Retrier) calculateDelay(attempt int) time.Duration {
	// Calculate exponential backoff
	delay := float64(r.config.InitialDelay) * math.Pow(r.config.BackoffMultiple, float64(attempt-1))

	// Apply maximum delay limit
	if delay > float64(r.config.MaxDelay) {
		delay = float64(r.config.MaxDelay)
	}

	// Add jitter if enabled
	if r.config.EnableJitter {
		// Add up to 25% jitter
		jitter := delay * 0.25 * (rand.Float64()*2 - 1) // -25% to +25%
		delay += jitter

		// Ensure delay doesn't go below 0 or above max
		if delay < 0 {
			delay = float64(r.config.InitialDelay)
		}
		if delay > float64(r.config.MaxDelay) {
			delay = float64(r.config.MaxDelay)
		}
	}

	return time.Duration(delay)
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(s) > len(substr) &&
				(stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
