package anaf

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	BaseURL = "https://webservicesp.anaf.ro/api/PlatitorTvaRest/v9/tva"

	defaultTimeout        = 5 * time.Second
	defaultRequestSpacing = time.Second
	defaultCacheTTL       = 10 * time.Minute
	defaultCacheCapacity  = 1000
	defaultBodyLimit      = 1 << 20
)

type config struct {
	baseURL        string
	httpClient     *http.Client
	now            func() time.Time
	logger         *slog.Logger
	timeout        time.Duration
	requestSpacing time.Duration
	cacheTTL       time.Duration
	cacheCapacity  int
	bodyLimit      int64
}

func defaultConfig() config {
	return config{
		baseURL:        BaseURL,
		httpClient:     &http.Client{},
		now:            time.Now,
		logger:         slog.New(slog.DiscardHandler),
		timeout:        defaultTimeout,
		requestSpacing: defaultRequestSpacing,
		cacheTTL:       defaultCacheTTL,
		cacheCapacity:  defaultCacheCapacity,
		bodyLimit:      defaultBodyLimit,
	}
}

func (c config) validate() error {
	if strings.TrimSpace(c.baseURL) == "" {
		return errors.New("anaf: base URL is required")
	}
	if c.httpClient == nil {
		return errors.New("anaf: HTTP client must not be nil")
	}
	if c.now == nil {
		return errors.New("anaf: clock must not be nil")
	}
	if c.logger == nil {
		return errors.New("anaf: logger must not be nil")
	}
	if c.timeout <= 0 {
		return fmt.Errorf("anaf: timeout must be positive, got %v", c.timeout)
	}
	if c.requestSpacing < 0 {
		return fmt.Errorf("anaf: request spacing must not be negative, got %v", c.requestSpacing)
	}
	if c.cacheTTL < 0 {
		return fmt.Errorf("anaf: cache TTL must not be negative, got %v", c.cacheTTL)
	}
	if c.cacheCapacity < 0 {
		return fmt.Errorf("anaf: cache capacity must not be negative, got %d", c.cacheCapacity)
	}
	if c.bodyLimit <= 0 {
		return fmt.Errorf("anaf: body limit must be positive, got %d", c.bodyLimit)
	}
	return nil
}

type Option func(*config)

func WithBaseURL(baseURL string) Option {
	return func(c *config) {
		c.baseURL = baseURL
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *config) {
		c.httpClient = client
	}
}

func WithClock(now func() time.Time) Option {
	return func(c *config) {
		c.now = now
	}
}

func WithLogger(logger *slog.Logger) Option {
	return func(c *config) {
		c.logger = logger
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *config) {
		c.timeout = timeout
	}
}

func WithRequestSpacing(spacing time.Duration) Option {
	return func(c *config) {
		c.requestSpacing = spacing
	}
}

func WithCache(ttl time.Duration, capacity int) Option {
	return func(c *config) {
		c.cacheTTL = ttl
		c.cacheCapacity = capacity
	}
}

func WithBodyLimit(limit int64) Option {
	return func(c *config) {
		c.bodyLimit = limit
	}
}
