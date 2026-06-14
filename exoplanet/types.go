package exoplanet

// Planet holds flattened planet metadata from the NASA Exoplanet Archive.
// Pointer fields represent measurements that may be absent (null) in the archive.
type Planet struct {
	Name              string   `json:"name"                  kit:"id"`
	HostStar          string   `json:"host_star"`
	MassEarth         *float64 `json:"mass_earth,omitempty"`
	RadiusEarth       *float64 `json:"radius_earth,omitempty"`
	OrbitalPeriodDays *float64 `json:"orbital_period_days,omitempty"`
	DistanceParsec    *float64 `json:"distance_parsec,omitempty"`
	DiscoveryMethod   string   `json:"discovery_method,omitempty"`
	DiscoveryYear     *int     `json:"discovery_year,omitempty"`
}

// fromWire converts the TAP wire record into the exported Planet type.
func fromWire(w wirePlanet) Planet {
	return Planet{
		Name:              w.PlName,
		HostStar:          w.Hostname,
		MassEarth:         w.PlBmasse,
		RadiusEarth:       w.PlRade,
		OrbitalPeriodDays: w.PlOrbper,
		DistanceParsec:    w.SyDist,
		DiscoveryMethod:   w.Discoverymethod,
		DiscoveryYear:     w.DiscYear,
	}
}
