// Package geocoder turns an organisation's address into a position, with
// Mapbox geocoding v6 or Geo (geo.appleby.cloud, through go-geo).
package geocoder

import (
	"context"
	"fmt"
	"strings"
	"time"

	geo "github.com/aidenappl/go-geo"

	"github.com/aidenappl/RootedGeocoder/structs"
)

// GEO_APP is the Geo app name; go-geo reads its key as ROOTED_GEO_API_KEY.
const GEO_APP = "rooted"

// Position is a WGS 84 point.
type Position struct {
	Lat float64
	Lng float64
}

// Geocoder places one organisation's address.
type Geocoder interface {
	Geocode(organisation structs.Organisation) (*Position, error)
}

// New picks the provider: "geo" (the default when provider is empty; reads
// ROOTED_GEO_API_KEY from the environment, then Keyring; lanURL optional) or
// "mapbox" (opt-in fallback, needs mapboxToken).
func New(provider, mapboxToken, lanURL string) (Geocoder, error) {
	switch strings.ToLower(provider) {
	case "mapbox":
		if mapboxToken == "" {
			return nil, fmt.Errorf("GEOCODER_PROVIDER=mapbox needs MAPBOX_ACCESS_TOKEN")
		}
		return mapboxGeocoder{token: mapboxToken}, nil
	case "geo", "":
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		opts := []geo.Option{}
		if lanURL != "" {
			opts = append(opts, geo.WithLANURL(lanURL))
		}
		c, err := geo.NewFromKeyring(ctx, GEO_APP, opts...)
		if err != nil {
			return nil, fmt.Errorf("GEOCODER_PROVIDER=geo: %w", err)
		}
		return geoGeocoder{client: c}, nil
	}
	return nil, fmt.Errorf("unknown GEOCODER_PROVIDER %q (want mapbox or geo)", provider)
}
