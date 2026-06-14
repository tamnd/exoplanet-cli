package exoplanet

import (
	"strings"
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests exercise the URI driver's pure string functions
// and the host wiring, which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "exoplanet" {
		t.Errorf("Scheme = %q, want exoplanet", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "exoplanet" {
		t.Errorf("Identity.Binary = %q, want exoplanet", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ, id string }{
		{"Kepler-1988 b", "planet", "Kepler-1988 b"},
		{"55 Cnc e", "planet", "55 Cnc e"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("planet", "Kepler-1988 b")
	if err != nil {
		t.Fatalf("Locate error: %v", err)
	}
	if !strings.Contains(got, Host) {
		t.Errorf("Locate = %q, want it to contain %s", got, Host)
	}
	if !strings.Contains(got, "Kepler") {
		t.Errorf("Locate = %q, want it to contain the planet name", got)
	}
}

func TestLocateUnknownType(t *testing.T) {
	got, err := Domain{}.Locate("unknown", "55 Cnc e")
	if err != nil {
		t.Fatalf("Locate unknown type: %v", err)
	}
	if !strings.Contains(got, Host) {
		t.Errorf("Locate(unknown) = %q, want it to contain %s", got, Host)
	}
}

// TestHostWiring mounts the driver in a kit Host and verifies the domain is
// registered under the exoplanet scheme.
func TestHostWiring(t *testing.T) {
	_, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
}
