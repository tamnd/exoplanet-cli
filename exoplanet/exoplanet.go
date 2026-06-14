// Package exoplanet is the library behind the exoplanet command line:
// the HTTP client, request shaping, and typed data models for the NASA
// Exoplanet Archive TAP service (https://exoplanetarchive.ipac.caltech.edu/TAP/).
//
// Queries are written in ADQL (SELECT TOP N ... FROM ps WHERE ...). No API key
// or registration is required. The Client paces requests, sets a real
// User-Agent, and retries transient failures (429 and 5xx).
package exoplanet

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Host is the API hostname.
const Host = "exoplanetarchive.ipac.caltech.edu"

// BaseURL is the root every TAP request is built from.
const BaseURL = "https://" + Host + "/TAP"

// cols is the fixed SELECT list used by every query.
const cols = "pl_name,hostname,pl_bmasse,pl_rade,pl_orbper,sy_dist,discoverymethod,disc_year"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults for the NASA TAP service.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: "exoplanet-cli/0.1.0 (github.com/tamnd/exoplanet-cli)",
		Rate:      300 * time.Millisecond,
		Timeout:   60 * time.Second,
		Retries:   3,
	}
}

// Client talks to the NASA Exoplanet Archive TAP service over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// get fetches a TAP sync query and returns the response body.
func (c *Client) get(ctx context.Context, adql string) ([]byte, error) {
	rawURL := c.cfg.BaseURL + "/sync?query=" + url.QueryEscape(adql) + "&format=json"
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("exoplanet: all %d attempts failed: %w", c.cfg.Retries+1, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("exoplanet: HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("exoplanet: HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// query runs an ADQL query and returns the results as []Planet.
func (c *Client) query(ctx context.Context, adql string) ([]Planet, error) {
	body, err := c.get(ctx, adql)
	if err != nil {
		return nil, err
	}
	var rows []wirePlanet
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("exoplanet: parse response: %w", err)
	}
	out := make([]Planet, len(rows))
	for i, w := range rows {
		out[i] = fromWire(w)
	}
	return out, nil
}

// --- wire type (TAP JSON uses column names directly) ---

type wirePlanet struct {
	PlName          string   `json:"pl_name"`
	Hostname        string   `json:"hostname"`
	PlBmasse        *float64 `json:"pl_bmasse"`
	PlRade          *float64 `json:"pl_rade"`
	PlOrbper        *float64 `json:"pl_orbper"`
	SyDist          *float64 `json:"sy_dist"`
	Discoverymethod string   `json:"discoverymethod"`
	DiscYear        *int     `json:"disc_year"`
}

// --- API methods ---

// SearchByName returns planets whose name contains fragment (ADQL LIKE '%fragment%').
func (c *Client) SearchByName(ctx context.Context, fragment string, limit int) ([]Planet, error) {
	adql := fmt.Sprintf("SELECT TOP %d %s FROM ps WHERE pl_name LIKE '%%%s%%' ORDER BY pl_name",
		limit, cols, fragment)
	return c.query(ctx, adql)
}

// GetPlanet returns the single planet with an exact name match.
func (c *Client) GetPlanet(ctx context.Context, name string) (*Planet, error) {
	adql := fmt.Sprintf("SELECT TOP 1 %s FROM ps WHERE pl_name='%s'", cols, name)
	planets, err := c.query(ctx, adql)
	if err != nil {
		return nil, err
	}
	if len(planets) == 0 {
		return nil, fmt.Errorf("exoplanet: planet %q not found", name)
	}
	return &planets[0], nil
}

// GetByHost returns all confirmed planets orbiting a named host star.
func (c *Client) GetByHost(ctx context.Context, host string, limit int) ([]Planet, error) {
	adql := fmt.Sprintf("SELECT TOP %d %s FROM ps WHERE hostname='%s' ORDER BY pl_name",
		limit, cols, host)
	return c.query(ctx, adql)
}

// ListByMethod returns planets discovered by a given method.
func (c *Client) ListByMethod(ctx context.Context, method string, limit int) ([]Planet, error) {
	adql := fmt.Sprintf("SELECT TOP %d %s FROM ps WHERE discoverymethod='%s' ORDER BY disc_year DESC",
		limit, cols, method)
	return c.query(ctx, adql)
}
