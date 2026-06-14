package exoplanet

import (
	"context"
	"fmt"
	"net/url"

	"github.com/tamnd/any-cli/kit"
)

func init() { kit.Register(Domain{}) }

// Domain is the exoplanet driver for the kit framework.
type Domain struct{}

// Info describes the scheme, hostnames, and binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "exoplanet",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "exoplanet",
			Short:  "A command line for the NASA Exoplanet Archive.",
			Long: `A command line for the NASA Exoplanet Archive TAP service.

exoplanet queries the public ADQL interface at exoplanetarchive.ipac.caltech.edu,
shapes the results into clean records, and prints output that pipes into the rest
of your tools. No API key or registration required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/exoplanet-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "search", Group: "read", List: true,
		Summary: "Search planets by name fragment",
		Args:    []kit.Arg{{Name: "name", Help: "planet name fragment (e.g. Kepler)"}}}, searchOp)

	kit.Handle(app, kit.OpMeta{Name: "planet", Group: "read", Single: true,
		Summary: "Get a planet by exact name",
		Args:    []kit.Arg{{Name: "name", Help: "exact planet name (e.g. \"Kepler-1988 b\")"}}}, planetOp)

	kit.Handle(app, kit.OpMeta{Name: "host", Group: "read", List: true,
		Summary: "List all planets of a host star",
		Args:    []kit.Arg{{Name: "name", Help: "host star name (e.g. Kepler-11)"}}}, hostOp)

	kit.Handle(app, kit.OpMeta{Name: "list", Group: "read", List: true,
		Summary: "List planets by discovery method",
		Args:    []kit.Arg{{Name: "method", Help: "discovery method (e.g. Transit)"}}}, listOp)
}

// newClient builds the Client from the kit Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type searchInput struct {
	Name   string  `kit:"arg" help:"planet name fragment"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type planetInput struct {
	Name   string  `kit:"arg" help:"exact planet name"`
	Client *Client `kit:"inject"`
}

type hostInput struct {
	Name   string  `kit:"arg" help:"host star name"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type listInput struct {
	Method string  `kit:"arg" help:"discovery method (e.g. Transit)"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func searchOp(ctx context.Context, in searchInput, emit func(*Planet) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	planets, err := in.Client.SearchByName(ctx, in.Name, limit)
	if err != nil {
		return err
	}
	for i := range planets {
		if err := emit(&planets[i]); err != nil {
			return err
		}
	}
	return nil
}

func planetOp(ctx context.Context, in planetInput, emit func(*Planet) error) error {
	p, err := in.Client.GetPlanet(ctx, in.Name)
	if err != nil {
		return err
	}
	return emit(p)
}

func hostOp(ctx context.Context, in hostInput, emit func(*Planet) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	planets, err := in.Client.GetByHost(ctx, in.Name, limit)
	if err != nil {
		return err
	}
	for i := range planets {
		if err := emit(&planets[i]); err != nil {
			return err
		}
	}
	return nil
}

func listOp(ctx context.Context, in listInput, emit func(*Planet) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	planets, err := in.Client.ListByMethod(ctx, in.Method, limit)
	if err != nil {
		return err
	}
	for i := range planets {
		if err := emit(&planets[i]); err != nil {
			return err
		}
	}
	return nil
}

// Classify turns any accepted input into (type, id).
func (Domain) Classify(input string) (string, string, error) {
	return "planet", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "planet":
		return fmt.Sprintf("https://%s/overview?objname=%s", Host, url.QueryEscape(id)), nil
	default:
		return fmt.Sprintf("https://%s/overview?objname=%s", Host, url.QueryEscape(id)), nil
	}
}
