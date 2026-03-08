package expo

import (
	"net/http"
	"os"
	"time"
)

const (
	defaultConcurrentRequestLimit = 6
	defaultRetryMinTimeout        = 1 * time.Second
)

// Client is an Expo push notification API client.
type Client struct {
	httpClient      *http.Client
	baseURL         string
	accessToken     string
	retryMinTimeout time.Duration
	sem             chan struct{}
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithAccessToken sets the Expo access token for authenticated requests.
func WithAccessToken(token string) ClientOption {
	return func(c *Client) {
		c.accessToken = token
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithMaxConcurrentRequests sets the maximum number of concurrent API requests.
func WithMaxConcurrentRequests(n int) ClientOption {
	return func(c *Client) {
		if n > 0 {
			c.sem = make(chan struct{}, n)
		}
	}
}

// WithRetryMinTimeout sets the minimum timeout for the first retry attempt.
// Subsequent retries use exponential backoff (timeout * 2^attempt).
func WithRetryMinTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.retryMinTimeout = d
	}
}

// WithBaseURL overrides the Expo API base URL.
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = url
	}
}

// NewClient creates a new Expo push notification client.
//
// By default it uses http.DefaultClient, reads the base URL from the
// EXPO_BASE_URL environment variable (falling back to DefaultBaseURL),
// allows 6 concurrent requests, and retries with a 1 second minimum timeout.
func NewClient(opts ...ClientOption) *Client {
	baseURL := os.Getenv("EXPO_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	c := &Client{
		httpClient:      http.DefaultClient,
		baseURL:         baseURL,
		retryMinTimeout: defaultRetryMinTimeout,
		sem:             make(chan struct{}, defaultConcurrentRequestLimit),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}
