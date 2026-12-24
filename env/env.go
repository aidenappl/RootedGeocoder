package env

import (
	"fmt"
	"os"
)

var (
	DBPassword = getEnvOrPanic("DB_PASSWORD")
	DBHost     = getEnv("DB_HOST", "localhost")
	// GeocoderProvider is "geo" (default: Geo via go-geo, needs
	// ROOTED_GEO_API_KEY in env or Keyring) or "mapbox" (opt-in fallback,
	// needs MAPBOX_ACCESS_TOKEN).
	GeocoderProvider  = getEnv("GEOCODER_PROVIDER", "geo")
	MapboxAccessToken = getEnv("MAPBOX_ACCESS_TOKEN", "")
	// GeoLANURL is Geo's h2c gRPC address on the LAN (optional).
	GeoLANURL = getEnv("GEO_LAN_URL", "")
)

func getEnv(key string, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}

	return fallback
}

func getEnvOrPanic(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		panic(fmt.Sprintf("❌ missing required environment variable: '%v'\n", key))
	}
	return value
}
