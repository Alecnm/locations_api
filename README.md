# Locations API

A small read-only REST API written in Go for countries, states, and cities.
The data comes from `locations.json` and is compiled into the application binary.

## Requirements

- Go 1.26 or newer

## Run locally

Start the API with:

```bash
go run .
```

The server listens on:

```text
http://localhost:8085
```

### CORS configuration

Browser requests from other origins are disabled unless their exact origin is listed in `CORS_ALLOWED_ORIGINS`. Set the value as a comma-separated list when starting the API:

```bash
CORS_ALLOWED_ORIGINS="http://localhost:8080,http://127.0.0.1:3000,https://1web4you.com" ./locations_api
```

Do not include paths such as `/locations_test/`; an origin contains only the scheme, host, and optional port. Do not use `*` when access should be restricted. CORS does not replace authentication or authorization; it only controls which browser origins may read responses.

Try the endpoints:

```bash
curl http://localhost:8085/countries
curl http://localhost:8085/countries/1/states
curl http://localhost:8085/states/3901/cities
curl http://localhost:8085/openapi.json
```

## Build a binary

Build an executable for the current system:

```bash
go build -ldflags="-s -w" -o locations_api main.go
```

Run it:

```bash
./locations_api
```

For a Linux AMD64 binary:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -ldflags="-s -w" -o locations_api main.go
```

Because `locations.json` is embedded, the executable can run without the JSON file beside it.
If the JSON data changes, rebuild the binary.

## Endpoints

All endpoints are read-only and use `GET` requests.

### Swagger documentation

Open the interactive API documentation in a browser:

```text
http://localhost:8085/swagger
```

The raw OpenAPI document is available at:

```text
GET /openapi.json
```

The OpenAPI definition is kept in `openapi.json` and the Swagger UI page in `swagger.html`; both are embedded into the binary. The Swagger UI page loads its interface from a public CDN, while the API itself does not require an external Go dependency for documentation.

If the API is deployed behind a reverse proxy under a path prefix, expose both `/swagger` and `/openapi.json` under that same prefix. The Swagger page resolves the OpenAPI URL relative to its deployed path.

### List countries

```text
GET /countries
```

Returns only country IDs and names, which keeps the response small for a frontend select:

```json
[
  {
    "id": 1,
    "name": "Afghanistan"
  }
]
```

### List countries in a language

Use the `lang` query parameter. The value must match a key in the country's `translations` object.

```text
GET /countries?lang=es
GET /countries?lang=pt-BR
GET /countries?lang=fr
```

If a translation is not available, the default country name is returned.

### Get one country

```text
GET /countries/{countryID}
```

Example:

```bash
curl http://localhost:8085/countries/1
```

This returns the complete country object, including its states and cities.

### List states for a country

```text
GET /countries/{countryID}/states
```

Example:

```bash
curl http://localhost:8085/countries/1/states
```

The response contains only state IDs and names:

```json
[
  {
    "id": 3901,
    "name": "Badakhshan"
  }
]
```

### List cities for a state

```text
GET /states/{stateID}/cities
```

Example:

```bash
curl http://localhost:8085/states/3901/cities
```

The response contains only city IDs and names.

## Frontend select flow

The endpoints are designed for cascading selects:

1. Load `/countries`.
2. When a country is selected, load `/countries/{countryID}/states`.
3. When a state is selected, load `/states/{stateID}/cities`.

This avoids sending the complete nested dataset to the frontend.

## Optimization

The JSON is parsed once when the application starts. The API then builds in-memory indexes and option lists:

- Countries are indexed by ID.
- States are indexed by ID.
- State options are precomputed for each country.
- City options are precomputed for each state.

Requests use these in-memory maps instead of scanning the full nested dataset each time. The default `/countries` response also reuses a precomputed list.

The Go HTTP server handles requests concurrently. Additional goroutines are not needed for these fast, read-only in-memory lookups.

A database is not required because the data is static and read-only. A database would be more useful if the data needed frequent updates, writes, pagination, or complex searches.

## Tests

Run the tests with:

```bash
go test ./...
```
