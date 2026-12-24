package geocoder

import (
	"strings"
	"testing"

	"github.com/aidenappl/RootedGeocoder/structs"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name, provider, token string
		wantErr               bool
	}{
		{"mapbox with token", "mapbox", "pk.x", false},
		{"mapbox without token", "mapbox", "", true},
		{"unknown provider", "here", "pk.x", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.provider, tt.token, "")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// An empty provider means Geo: it must never fall back to Mapbox, even with a
// Mapbox token set. Without a Geo key it fails as the geo provider.
func TestNewDefaultIsGeo(t *testing.T) {
	g, err := New("", "pk.x", "")
	if err != nil {
		if !strings.Contains(err.Error(), "GEOCODER_PROVIDER=geo") {
			t.Fatalf("err = %v, want a geo provider error", err)
		}
		return
	}
	if _, ok := g.(geoGeocoder); !ok {
		t.Fatalf("got %T, want geoGeocoder", g)
	}
}

func TestStructuredRequest(t *testing.T) {
	r := StructuredRequest(structs.Organisation{AddressLine1: "1 Main St", City: "Boulder", State: "CO", ZipCode: "80302"})
	a := r.Address
	if a.Street != "1 Main St" || a.Locality != "Boulder" || a.Region != "CO" || a.Postcode != "80302" || a.Country != "US" {
		t.Fatalf("address = %+v", a)
	}
	if r.Limit != 1 || len(r.Countries) != 1 || r.Countries[0] != "US" {
		t.Fatalf("request = %+v", r)
	}
}
