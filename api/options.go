package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/internal/client"
)

// DefaultMaxResponseSize is the default maximum successful response body size.
const DefaultMaxResponseSize int64 = 64 << 20

// Config holds client configuration settings
type Config struct {
	baseURL         string
	httpClient      *http.Client
	timeout         time.Duration
	retryPolicy     client.RetryPolicy
	maxResponseSize int64
	logger          *slog.Logger
}

// Option represents a function for configuring the client
type Option func(*Config)

// defaultConfig returns default configuration settings
func defaultConfig() *Config {
	return &Config{
		baseURL:         "https://api.zenmoney.ru/v8/",
		httpClient:      &http.Client{},
		timeout:         30 * time.Second,
		retryPolicy:     client.RetryPolicy{Attempts: 3, WaitTime: time.Second, RetryWrites: true},
		maxResponseSize: DefaultMaxResponseSize,
		logger:          slog.New(slog.DiscardHandler),
	}
}

// WithMaxResponseSize limits successful response bodies to maxBytes.
// maxBytes must be positive and less than the maximum int64 value.
func WithMaxResponseSize(maxBytes int64) Option {
	return func(c *Config) {
		c.maxResponseSize = maxBytes
	}
}

// WithBaseURL sets the base URL used for API requests. The URL must be absolute,
// use HTTP or HTTPS, and must not contain a query or fragment.
func WithBaseURL(url string) Option {
	return func(c *Config) {
		c.baseURL = url
	}
}

// WithHTTPClient sets the HTTP client used to send requests. The client must not
// be nil. A custom Transport can be used to add tracing, metrics, or other HTTP
// middleware.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Config) {
		c.httpClient = client
	}
}

// WithTimeout limits a complete SDK operation, including all retry attempts and
// waits between them. A zero timeout disables the SDK-level deadline; a negative
// timeout is rejected by NewClient.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		c.timeout = timeout
	}
}

// WithRetryPolicy configures retries for transport failures. attempts is the
// number of retries after the initial request, and waitTime is the delay between
// attempts. The total including the initial request must fit in an int.
// HTTP error responses are not retried automatically.
func WithRetryPolicy(attempts int, waitTime time.Duration) Option {
	return func(c *Config) {
		c.retryPolicy.Attempts = attempts
		c.retryPolicy.WaitTime = waitTime
		c.retryPolicy.Exponential = false
		c.retryPolicy.MaxWaitTime = 0
	}
}

// WithExponentialBackoff allows attempts transport retries after the initial
// request. The total attempt count must fit in an int. The first delay
// ceiling is baseDelay. It doubles on each retry up to
// maxDelay. Each wait is drawn uniformly from half the ceiling (rounded up)
// through the ceiling, inclusive. Both delays must be positive and maxDelay
// must be at least baseDelay. The last of WithRetryPolicy and
// WithExponentialBackoff wins. Neither option retries HTTP error responses.
func WithExponentialBackoff(attempts int, baseDelay, maxDelay time.Duration) Option {
	return func(c *Config) {
		c.retryPolicy.Attempts = attempts
		c.retryPolicy.WaitTime = baseDelay
		c.retryPolicy.Exponential = true
		c.retryPolicy.MaxWaitTime = maxDelay
	}
}

// WithWriteRetries controls whether Sync retries transport failures when the
// request contains changes or deletions. The v3 default is true. Setting false
// limits those calls to one SDK attempt. Pulls, forceFetch without changes and
// suggestions still use the configured retry policy, regardless of option order.
func WithWriteRetries(enabled bool) Option {
	return func(c *Config) {
		c.retryPolicy.RetryWrites = enabled
	}
}

// WithLogger enables optional structured diagnostics using logger. The SDK logs
// request metadata, outcomes, and retry decisions, but never authorization
// headers or request and response bodies. Passing nil disables diagnostics.
// Logging levels and output formatting are configured by the logger's handler.
func WithLogger(logger *slog.Logger) Option {
	return func(c *Config) {
		c.logger = logger
	}
}
