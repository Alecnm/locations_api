package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

//go:embed locations.json
var locationsJSON []byte

//go:embed openapi.json swagger.html
var documentationFS embed.FS

type Country struct {
	ID             int               `json:"id"`
	Name           string            `json:"name"`
	ISO3           string            `json:"iso3"`
	ISO2           string            `json:"iso2"`
	NumericCode    string            `json:"numeric_code"`
	PhoneCode      string            `json:"phonecode"`
	Capital        string            `json:"capital"`
	Currency       string            `json:"currency"`
	CurrencyName   string            `json:"currency_name"`
	CurrencySymbol string            `json:"currency_symbol"`
	TLD            string            `json:"tld"`
	Native         string            `json:"native"`
	Population     int64             `json:"population"`
	GDP            any               `json:"gdp"`
	Region         string            `json:"region"`
	RegionID       int               `json:"region_id"`
	Subregion      string            `json:"subregion"`
	SubregionID    int               `json:"subregion_id"`
	Nationality    string            `json:"nationality"`
	Timezones      []Timezone        `json:"timezones"`
	Translations   map[string]string `json:"translations"`
	Latitude       string            `json:"latitude"`
	Longitude      string            `json:"longitude"`
	Emoji          string            `json:"emoji"`
	EmojiU         string            `json:"emojiU"`
	States         []State           `json:"states"`
}

type Timezone struct {
	ZoneName      string `json:"zoneName"`
	GMTOffset     int    `json:"gmtOffset"`
	GMTOffsetName string `json:"gmtOffsetName"`
	Abbreviation  string `json:"abbreviation"`
	TZName        string `json:"tzName"`
}

type State struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ISO2      string `json:"iso2"`
	ISO31662  string `json:"iso3166_2"`
	Native    string `json:"native"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Type      string `json:"type"`
	Timezone  string `json:"timezone"`
	Cities    []City `json:"cities"`
}

type City struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Timezone  string `json:"timezone"`
}

type LocationOption struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type api struct {
	countries             []Country
	countriesByID         map[int]Country
	statesByID            map[int]State
	defaultCountryOptions []LocationOption
	stateOptionsByID      map[int][]LocationOption
	cityOptionsByID       map[int][]LocationOption
	allowedOrigins        map[string]struct{}
}

func newAPI(countries []Country) *api {
	return newAPIWithOrigins(countries, nil)
}

func newAPIWithOrigins(countries []Country, allowedOrigins []string) *api {
	service := &api{
		countries:             countries,
		countriesByID:         make(map[int]Country, len(countries)),
		statesByID:            make(map[int]State),
		defaultCountryOptions: make([]LocationOption, 0, len(countries)),
		stateOptionsByID:      make(map[int][]LocationOption),
		cityOptionsByID:       make(map[int][]LocationOption),
		allowedOrigins:        make(map[string]struct{}, len(allowedOrigins)),
	}
	for _, origin := range allowedOrigins {
		service.allowedOrigins[origin] = struct{}{}
	}

	for _, country := range countries {
		service.countriesByID[country.ID] = country
		service.defaultCountryOptions = append(service.defaultCountryOptions, LocationOption{ID: country.ID, Name: country.Name})

		stateOptions := make([]LocationOption, 0, len(country.States))
		for _, state := range country.States {
			service.statesByID[state.ID] = state
			stateOptions = append(stateOptions, LocationOption{ID: state.ID, Name: state.Name})

			cityOptions := make([]LocationOption, 0, len(state.Cities))
			for _, city := range state.Cities {
				cityOptions = append(cityOptions, LocationOption{ID: city.ID, Name: city.Name})
			}
			service.cityOptionsByID[state.ID] = cityOptions
		}
		service.stateOptionsByID[country.ID] = stateOptions
	}

	return service
}

func loadCountries(contents []byte) ([]Country, error) {
	var countries []Country
	if err := json.Unmarshal(contents, &countries); err != nil {
		return nil, fmt.Errorf("parse locations file: %w", err)
	}
	return countries, nil
}

func (service *api) handler(response http.ResponseWriter, request *http.Request) {
	origin := request.Header.Get("Origin")
	if _, allowed := service.allowedOrigins[origin]; allowed {
		response.Header().Set("Access-Control-Allow-Origin", origin)
		response.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		response.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		response.Header().Add("Vary", "Origin")
	}

	if request.Method == http.MethodOptions {
		if origin == "" {
			writeError(response, http.StatusBadRequest, "origin header is required")
			return
		}
		if _, allowed := service.allowedOrigins[origin]; !allowed {
			writeError(response, http.StatusForbidden, "origin is not allowed")
			return
		}
		response.WriteHeader(http.StatusNoContent)
		return
	}

	if request.Method != http.MethodGet {
		writeError(response, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.Trim(request.URL.Path, "/")
	parts := strings.Split(path, "/")
	switch {
	case path == "openapi.json":
		service.openapi(response)
	case path == "swagger":
		service.swagger(response)
	case path == "countries":
		writeJSON(response, http.StatusOK, service.countryOptions(request.URL.Query().Get("lang")))
	case len(parts) == 2 && parts[0] == "countries":
		service.country(response, parts[1])
	case len(parts) == 3 && parts[0] == "countries" && parts[2] == "states":
		service.states(response, parts[1])
	case len(parts) == 3 && parts[0] == "states" && parts[2] == "cities":
		service.cities(response, parts[1])
	default:
		writeError(response, http.StatusNotFound, "endpoint not found")
	}
}

func (service *api) openapi(response http.ResponseWriter) {
	contents, err := documentationFS.ReadFile("openapi.json")
	if err != nil {
		writeError(response, http.StatusInternalServerError, "OpenAPI document unavailable")
		return
	}
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(http.StatusOK)
	_, _ = response.Write(contents)
}

func (service *api) swagger(response http.ResponseWriter) {
	contents, err := documentationFS.ReadFile("swagger.html")
	if err != nil {
		writeError(response, http.StatusInternalServerError, "Swagger page unavailable")
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.WriteHeader(http.StatusOK)
	_, _ = response.Write(contents)
}

func (service *api) country(response http.ResponseWriter, id string) {
	countryID, err := strconv.Atoi(id)
	if err != nil {
		writeError(response, http.StatusBadRequest, "country id must be a number")
		return
	}
	country, ok := service.countriesByID[countryID]
	if ok {
		writeJSON(response, http.StatusOK, country)
		return
	}
	writeError(response, http.StatusNotFound, "country not found")
}

func (service *api) states(response http.ResponseWriter, id string) {
	countryID, err := strconv.Atoi(id)
	if err != nil {
		writeError(response, http.StatusBadRequest, "country id must be a number")
		return
	}
	options, ok := service.stateOptionsByID[countryID]
	if ok {
		writeJSON(response, http.StatusOK, options)
		return
	}
	writeError(response, http.StatusNotFound, "country not found")
}

func (service *api) cities(response http.ResponseWriter, id string) {
	stateID, err := strconv.Atoi(id)
	if err != nil {
		writeError(response, http.StatusBadRequest, "state id must be a number")
		return
	}
	options, ok := service.cityOptionsByID[stateID]
	if ok {
		writeJSON(response, http.StatusOK, options)
		return
	}
	writeError(response, http.StatusNotFound, "state not found")
}

func (service *api) countryOptions(language string) []LocationOption {
	if language == "" {
		return service.defaultCountryOptions
	}

	options := make([]LocationOption, 0, len(service.countries))
	for _, country := range service.countries {
		name := country.Name
		if translatedName, ok := country.Translations[language]; language != "" && ok {
			name = translatedName
		}
		options = append(options, LocationOption{ID: country.ID, Name: name})
	}
	return options
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, status int, message string) {
	writeJSON(response, status, map[string]string{"error": message})
}

func main() {
	countries, err := loadCountries(locationsJSON)
	if err != nil {
		log.Fatal(err)
	}

	service := newAPI(countries)
	service.allowedOrigins = configuredOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	http.HandleFunc("/", service.handler)
	port := ":8085"
	fmt.Printf("Server is running on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func configuredOrigins(value string) map[string]struct{} {
	origins := make(map[string]struct{})
	for _, origin := range strings.Split(value, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			origins[origin] = struct{}{}
		}
	}
	return origins
}
