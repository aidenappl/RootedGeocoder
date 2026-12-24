# RootedGeocoder

One-off CLI that fills in `lat`/`lng` for Rooted organisation locations (`website.organisation_locations`) that have a full address but no position.

## Configuration

| Env var | Default | What it does |
|---|---|---|
| `DB_PASSWORD` | required | Postgres password for the `rooted` database |
| `DB_HOST` | `localhost` | Postgres host |
| `GEOCODER_PROVIDER` | `geo` | `geo` (Geo, geo.appleby.cloud, via `go-geo`) or `mapbox` (Mapbox geocoding v6, opt-in fallback) |
| `MAPBOX_ACCESS_TOKEN` | — | Required with `GEOCODER_PROVIDER=mapbox` |
| `ROOTED_GEO_API_KEY` | — | Geo `geo_sk_` backend key, required with `GEOCODER_PROVIDER=geo`; read from the env, then Keyring (`KEYRING_*` token) |
| `GEO_LAN_URL` | — | Optional: Geo's h2c gRPC address on the LAN |

## Development

| Command | What it does |
|---|---|
| `dev run` | Run the geocoder (asks before writing) |
| `dev build` | Build `bin/app` |
| `dev test` | Run tests |
| `dev check` | gofmt, vet, test |
