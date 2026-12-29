package anaf

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/madalinpopa/rokit/cui"
	"github.com/madalinpopa/rokit/rotime"
)

type Client struct {
	baseURL        string
	httpClient     *http.Client
	now            func() time.Time
	logger         *slog.Logger
	location       *time.Location
	timeout        time.Duration
	requestSpacing time.Duration
	cacheTTL       time.Duration
	cacheCapacity  int
	bodyLimit      int64

	throttleMu sync.Mutex
	next       time.Time

	cacheMu sync.Mutex
	cache   map[string]cachedCompany

	inflightMu sync.Mutex
	inflight   map[string]*inflightCall
}

type cachedCompany struct {
	company Company
	expires time.Time
}

type inflightCall struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int
	company Company
	err     error
}

func NewClient(opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	location, err := rotime.Bucharest()
	if err != nil {
		return nil, err
	}
	withoutRedirects := *cfg.httpClient
	withoutRedirects.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &Client{
		baseURL:        cfg.baseURL,
		httpClient:     &withoutRedirects,
		now:            cfg.now,
		logger:         cfg.logger,
		location:       location,
		timeout:        cfg.timeout,
		requestSpacing: cfg.requestSpacing,
		cacheTTL:       cfg.cacheTTL,
		cacheCapacity:  cfg.cacheCapacity,
		bodyLimit:      cfg.bodyLimit,
		cache:          map[string]cachedCompany{},
		inflight:       map[string]*inflightCall{},
	}, nil
}

func (c *Client) Lookup(ctx context.Context, id cui.CUI) (Company, error) {
	if id.IsZero() {
		return Company{}, ErrInvalidCUI
	}
	start := time.Now()
	if company, ok := c.cached(id); ok {
		c.logger.InfoContext(ctx, "company lookup", "outcome", "cached", "duration", time.Since(start))
		return company, nil
	}
	company, fromCache, err := c.fetchCoalesced(ctx, id)
	switch {
	case fromCache:
		c.logger.InfoContext(ctx, "company lookup", "outcome", "cached", "duration", time.Since(start))
		return company, nil
	case err == nil:
		c.logger.InfoContext(ctx, "company lookup", "outcome", "found", "duration", time.Since(start))
		return company, nil
	case errors.Is(err, ErrNotFound):
		c.logger.InfoContext(ctx, "company lookup", "outcome", "not_found", "duration", time.Since(start))
		return Company{}, err
	case ctx.Err() != nil:
		c.logger.InfoContext(ctx, "company lookup", "outcome", "canceled", "duration", time.Since(start), "err", ctx.Err())
		return Company{}, fmt.Errorf("anaf lookup: %w", ctx.Err())
	default:
		c.logger.WarnContext(ctx, "company lookup", "outcome", "unavailable", "duration", time.Since(start), "err", err)
		return Company{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
}

func (c *Client) fetchCoalesced(ctx context.Context, id cui.CUI) (Company, bool, error) {
	if err := ctx.Err(); err != nil {
		return Company{}, false, err
	}
	key := id.String()
	c.inflightMu.Lock()
	if company, ok := c.cached(id); ok {
		c.inflightMu.Unlock()
		return company, true, nil
	}
	call, exists := c.inflight[key]
	if !exists {
		fetchCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		call = &inflightCall{
			done:   make(chan struct{}),
			cancel: cancel,
		}
		c.inflight[key] = call
		go func() {
			defer cancel()
			company, err := c.fetch(fetchCtx, id)
			if err == nil {
				c.store(id, company)
			}
			call.company = company
			call.err = err
			c.inflightMu.Lock()
			if c.inflight[key] == call {
				delete(c.inflight, key)
			}
			c.inflightMu.Unlock()
			close(call.done)
		}()
	}
	call.waiters++
	c.inflightMu.Unlock()

	select {
	case <-call.done:
		return call.company, false, call.err
	case <-ctx.Done():
		c.inflightMu.Lock()
		call.waiters--
		if call.waiters == 0 {
			if c.inflight[key] == call {
				delete(c.inflight, key)
			}
			call.cancel()
		}
		c.inflightMu.Unlock()
		return Company{}, false, ctx.Err()
	}
}

func (c *Client) fetch(ctx context.Context, id cui.CUI) (Company, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err := c.wait(ctx); err != nil {
		return Company{}, err
	}
	body, err := c.post(ctx, id)
	if err != nil {
		return Company{}, err
	}
	var result lookupResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return Company{}, errors.New("decode response: invalid JSON")
	}
	for _, company := range result.Found {
		if cuiText(company.General.CUI) == id.String() {
			return company.company(id), nil
		}
	}
	for _, missing := range result.NotFound {
		if cuiText(missing) == id.String() {
			return Company{}, ErrNotFound
		}
	}
	return Company{}, errors.New("CUI missing from response")
}

func (c *Client) post(ctx context.Context, id cui.CUI) ([]byte, error) {
	payload, err := json.Marshal([]lookupRequest{{CUI: id.Int64(), Date: c.now().In(c.location).Format(time.DateOnly)}})
	if err != nil {
		return nil, fmt.Errorf("encode request: %v", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, c.bodyLimit+1))
	closeErr := resp.Body.Close()
	switch {
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	case readErr != nil:
		return nil, fmt.Errorf("read response: %v", readErr)
	case int64(len(body)) > c.bodyLimit:
		return nil, errors.New("response body over limit")
	case closeErr != nil:
		return nil, fmt.Errorf("close response: %v", closeErr)
	}
	return body, nil
}

func (c *Client) wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.requestSpacing <= 0 {
		return nil
	}
	c.throttleMu.Lock()
	now := c.now()
	slot := now
	if c.next.After(now) {
		slot = c.next
	}
	delay := slot.Sub(now)
	if deadline, ok := ctx.Deadline(); ok && delay >= time.Until(deadline) {
		c.throttleMu.Unlock()
		return errors.New("request queue longer than the lookup timeout")
	}
	c.next = slot.Add(c.requestSpacing)
	c.throttleMu.Unlock()

	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) cached(id cui.CUI) (Company, bool) {
	if c.cacheTTL <= 0 || c.cacheCapacity <= 0 {
		return Company{}, false
	}
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	entry, ok := c.cache[id.String()]
	if !ok || !c.now().Before(entry.expires) {
		return Company{}, false
	}
	return entry.company, true
}

func (c *Client) store(id cui.CUI, company Company) {
	if c.cacheTTL <= 0 || c.cacheCapacity <= 0 {
		return
	}
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	now := c.now()
	key := id.String()
	if _, ok := c.cache[key]; !ok && len(c.cache) >= c.cacheCapacity {
		maps.DeleteFunc(c.cache, func(_ string, entry cachedCompany) bool {
			return !now.Before(entry.expires)
		})
		for evicted := range c.cache {
			if len(c.cache) < c.cacheCapacity {
				break
			}
			delete(c.cache, evicted)
		}
	}
	c.cache[key] = cachedCompany{company: company, expires: now.Add(c.cacheTTL)}
}

func cuiText(value jsontext.Value) string {
	var number int64
	if err := json.Unmarshal(value, &number); err == nil {
		return strconv.FormatInt(number, 10)
	}
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return strings.TrimSpace(text)
	}
	return ""
}
