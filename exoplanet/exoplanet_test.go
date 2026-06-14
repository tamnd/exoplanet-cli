package exoplanet_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/exoplanet-cli/exoplanet"
)

// newTestClient creates a Client pointing at a test server. Rate is 0 for speed.
func newTestClient(t *testing.T, handler http.HandlerFunc) (*exoplanet.Client, func()) {
	t.Helper()
	srv := httptest.NewServer(handler)
	cfg := exoplanet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return exoplanet.NewClient(cfg), srv.Close
}

func serveJSON(t *testing.T, v any) http.HandlerFunc {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}
}

// --- fixtures ---

func f64(v float64) *float64 { return &v }
func fi(v int) *int          { return &v }

var keplerPlanets = []map[string]any{
	{
		"pl_name":         "Kepler-1988 b",
		"hostname":        "Kepler-1988",
		"pl_bmasse":       nil,
		"pl_rade":         1.5,
		"pl_orbper":       3.7,
		"sy_dist":         1200.0,
		"discoverymethod": "Transit",
		"disc_year":       2016,
	},
	{
		"pl_name":         "Kepler-442 b",
		"hostname":        "Kepler-442",
		"pl_bmasse":       36.0,
		"pl_rade":         1.34,
		"pl_orbper":       112.3,
		"sy_dist":         342.0,
		"discoverymethod": "Transit",
		"disc_year":       2015,
	},
}

var singlePlanet = []map[string]any{
	{
		"pl_name":         "55 Cnc e",
		"hostname":        "55 Cnc",
		"pl_bmasse":       8.08,
		"pl_rade":         1.88,
		"pl_orbper":       0.7365,
		"sy_dist":         12.34,
		"discoverymethod": "Radial Velocity",
		"disc_year":       2004,
	},
}

var hostPlanets = []map[string]any{
	{"pl_name": "Kepler-11 b", "hostname": "Kepler-11", "pl_bmasse": 1.9, "pl_rade": 1.8, "pl_orbper": 10.3, "sy_dist": 620.0, "discoverymethod": "Transit", "disc_year": 2010},
	{"pl_name": "Kepler-11 c", "hostname": "Kepler-11", "pl_bmasse": 2.9, "pl_rade": 2.87, "pl_orbper": 13.0, "sy_dist": 620.0, "discoverymethod": "Transit", "disc_year": 2010},
	{"pl_name": "Kepler-11 d", "hostname": "Kepler-11", "pl_bmasse": 7.3, "pl_rade": 3.12, "pl_orbper": 22.7, "sy_dist": 620.0, "discoverymethod": "Transit", "disc_year": 2010},
}

// TestSearchByName verifies count, names, and host star fields.
func TestSearchByName(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, keplerPlanets))
	defer close()

	planets, err := c.SearchByName(context.Background(), "Kepler", 20)
	if err != nil {
		t.Fatalf("SearchByName: %v", err)
	}
	if len(planets) != 2 {
		t.Fatalf("got %d planets, want 2", len(planets))
	}
	if planets[0].Name != "Kepler-1988 b" {
		t.Errorf("planets[0].Name = %q, want Kepler-1988 b", planets[0].Name)
	}
	if planets[0].HostStar != "Kepler-1988" {
		t.Errorf("planets[0].HostStar = %q, want Kepler-1988", planets[0].HostStar)
	}
	if planets[0].DiscoveryMethod != "Transit" {
		t.Errorf("planets[0].DiscoveryMethod = %q, want Transit", planets[0].DiscoveryMethod)
	}
}

// TestGetPlanet verifies all fields on a single planet lookup.
func TestGetPlanet(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, singlePlanet))
	defer close()

	p, err := c.GetPlanet(context.Background(), "55 Cnc e")
	if err != nil {
		t.Fatalf("GetPlanet: %v", err)
	}
	if p.Name != "55 Cnc e" {
		t.Errorf("Name = %q, want 55 Cnc e", p.Name)
	}
	if p.HostStar != "55 Cnc" {
		t.Errorf("HostStar = %q, want 55 Cnc", p.HostStar)
	}
	if p.MassEarth == nil || *p.MassEarth != 8.08 {
		t.Errorf("MassEarth = %v, want 8.08", p.MassEarth)
	}
	if p.RadiusEarth == nil || *p.RadiusEarth != 1.88 {
		t.Errorf("RadiusEarth = %v, want 1.88", p.RadiusEarth)
	}
	if p.DiscoveryMethod != "Radial Velocity" {
		t.Errorf("DiscoveryMethod = %q, want Radial Velocity", p.DiscoveryMethod)
	}
	if p.DiscoveryYear == nil || *p.DiscoveryYear != 2004 {
		t.Errorf("DiscoveryYear = %v, want 2004", p.DiscoveryYear)
	}
}

// TestGetByHost verifies all three planets of Kepler-11.
func TestGetByHost(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, hostPlanets))
	defer close()

	planets, err := c.GetByHost(context.Background(), "Kepler-11", 50)
	if err != nil {
		t.Fatalf("GetByHost: %v", err)
	}
	if len(planets) != 3 {
		t.Fatalf("got %d planets, want 3", len(planets))
	}
	for _, p := range planets {
		if p.HostStar != "Kepler-11" {
			t.Errorf("planet %q has HostStar=%q, want Kepler-11", p.Name, p.HostStar)
		}
	}
	if planets[0].Name != "Kepler-11 b" {
		t.Errorf("first planet = %q, want Kepler-11 b", planets[0].Name)
	}
}

// TestListByMethod verifies count and discovery method field.
func TestListByMethod(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, keplerPlanets))
	defer close()

	planets, err := c.ListByMethod(context.Background(), "Transit", 20)
	if err != nil {
		t.Fatalf("ListByMethod: %v", err)
	}
	if len(planets) != 2 {
		t.Fatalf("got %d planets, want 2", len(planets))
	}
	for _, p := range planets {
		if p.DiscoveryMethod != "Transit" {
			t.Errorf("planet %q has DiscoveryMethod=%q, want Transit", p.Name, p.DiscoveryMethod)
		}
	}
}

// TestRetryOn503 checks that the client retries on 503 and succeeds on the third try.
func TestRetryOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		b, _ := json.Marshal(singlePlanet)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := exoplanet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := exoplanet.NewClient(cfg)

	start := time.Now()
	planets, err := c.SearchByName(context.Background(), "55", 20)
	if err != nil {
		t.Fatalf("SearchByName after retries: %v", err)
	}
	if len(planets) == 0 {
		t.Error("expected at least one planet after retries")
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off (expected >= 500ms)")
	}
}

// TestEmptyResult verifies that an empty JSON array returns an empty slice without error.
func TestEmptyResult(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, []map[string]any{}))
	defer close()

	planets, err := c.SearchByName(context.Background(), "nonexistent", 20)
	if err != nil {
		t.Fatalf("SearchByName with empty result: %v", err)
	}
	if len(planets) != 0 {
		t.Errorf("got %d planets, want 0", len(planets))
	}
}

// TestNullFields verifies that null optional fields produce nil pointers without panicking.
func TestNullFields(t *testing.T) {
	fixture := []map[string]any{
		{
			"pl_name":         "Mystery b",
			"hostname":        "Mystery",
			"pl_bmasse":       nil,
			"pl_rade":         nil,
			"pl_orbper":       nil,
			"sy_dist":         nil,
			"discoverymethod": "Transit",
			"disc_year":       nil,
		},
	}
	c, close := newTestClient(t, serveJSON(t, fixture))
	defer close()

	planets, err := c.SearchByName(context.Background(), "Mystery", 1)
	if err != nil {
		t.Fatalf("SearchByName with null fields: %v", err)
	}
	if len(planets) != 1 {
		t.Fatalf("got %d planets, want 1", len(planets))
	}
	p := planets[0]
	if p.MassEarth != nil {
		t.Errorf("MassEarth = %v, want nil", p.MassEarth)
	}
	if p.RadiusEarth != nil {
		t.Errorf("RadiusEarth = %v, want nil", p.RadiusEarth)
	}
	if p.DiscoveryYear != nil {
		t.Errorf("DiscoveryYear = %v, want nil", p.DiscoveryYear)
	}
}

// TestUserAgent verifies that every request carries the exoplanet-cli User-Agent.
func TestUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		b, _ := json.Marshal([]map[string]any{})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := exoplanet.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := exoplanet.NewClient(cfg)

	_, err := c.ListByMethod(context.Background(), "Transit", 5)
	if err != nil {
		t.Fatalf("ListByMethod: %v", err)
	}
	if !strings.Contains(gotUA, "exoplanet-cli") {
		t.Errorf("User-Agent = %q, want it to contain exoplanet-cli", gotUA)
	}
}
