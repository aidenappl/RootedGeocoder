package geocoder

import (
	"context"
	"fmt"
	"time"

	geo "github.com/aidenappl/go-geo"

	"github.com/aidenappl/RootedGeocoder/structs"
)

// geoGeocoder geocodes with Geo's structured lookup.
type geoGeocoder struct{ client *geo.Client }

func (g geoGeocoder) Geocode(organisation structs.Organisation) (*Position, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := g.client.Structured(ctx, StructuredRequest(organisation))
	if err != nil {
		return nil, err
	}
	place, err := res.First()
	if err != nil {
		return nil, fmt.Errorf("no match for organisation %s: %w", organisation.Name, err)
	}
	return &Position{Lat: place.Position.Lat, Lng: place.Position.Lng}, nil
}

// StructuredRequest is an organisation's US address in parts. Address line 1
// goes in Street: Geo splits off the house number itself.
func StructuredRequest(o structs.Organisation) geo.StructuredRequest {
	return geo.StructuredRequest{
		Address: geo.StructuredAddress{
			Street:   o.AddressLine1,
			Locality: o.City,
			Region:   o.State,
			Postcode: o.ZipCode,
			Country:  "US",
		},
		Countries: []string{"US"},
		Limit:     1,
	}
}
