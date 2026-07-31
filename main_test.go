package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerReturnsCitiesForState(t *testing.T) {
	service := newAPI([]Country{
		{ID: 1, States: []State{{ID: 10, Cities: []City{{ID: 100, Name: "Kabul"}}}}},
	})

	request := httptest.NewRequest(http.MethodGet, "/states/10/cities", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if !strings.Contains(response.Body.String(), `"id":100`) || !strings.Contains(response.Body.String(), `"name":"Kabul"`) {
		t.Fatalf("expected Kabul in response, got %s", response.Body.String())
	}
}

func TestHandlerReturnsOpenAPIDocument(t *testing.T) {
	service := newAPI(nil)
	request := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var document map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &document); err != nil {
		t.Fatalf("decode OpenAPI document: %v", err)
	}
	if document["openapi"] != "3.0.3" {
		t.Fatalf("expected OpenAPI 3.0.3 document, got %v", document["openapi"])
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON content type, got %s", response.Header().Get("Content-Type"))
	}
}

func TestHandlerReturnsSwaggerPage(t *testing.T) {
	service := newAPI(nil)
	request := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	if !strings.Contains(response.Body.String(), "SwaggerUIBundle") || !strings.Contains(response.Body.String(), "window.location.pathname") || !strings.Contains(response.Body.String(), "openapi.json") {
		t.Fatalf("expected Swagger UI page, got %s", response.Body.String())
	}
}

func TestHandlerReturnsOnlyCountryOptions(t *testing.T) {
	service := newAPI([]Country{
		{ID: 1, Name: "Afghanistan", Translations: map[string]string{"es": "Afganistán"}, States: []State{{ID: 10, Name: "Badakhshan"}}},
	})

	request := httptest.NewRequest(http.MethodGet, "/countries", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var options []LocationOption
	if err := json.Unmarshal(response.Body.Bytes(), &options); err != nil {
		t.Fatalf("decode country options: %v", err)
	}
	if len(options) != 1 || options[0] != (LocationOption{ID: 1, Name: "Afghanistan"}) {
		t.Fatalf("expected country options, got %s", response.Body.String())
	}
}

func TestHandlerReturnsTranslatedCountryOptions(t *testing.T) {
	service := newAPI([]Country{
		{ID: 1, Name: "Afghanistan", Translations: map[string]string{"es": "Afganistán"}},
	})

	request := httptest.NewRequest(http.MethodGet, "/countries?lang=es", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	var options []LocationOption
	if err := json.Unmarshal(response.Body.Bytes(), &options); err != nil {
		t.Fatalf("decode translated country options: %v", err)
	}
	if len(options) != 1 || options[0] != (LocationOption{ID: 1, Name: "Afganistán"}) {
		t.Fatalf("expected translated country options, got %s", response.Body.String())
	}
}

func TestHandlerFallsBackToDefaultCountryName(t *testing.T) {
	service := newAPI([]Country{
		{ID: 1, Name: "Afghanistan", Translations: map[string]string{"es": "Afganistán"}},
	})

	request := httptest.NewRequest(http.MethodGet, "/countries?lang=xx", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	var options []LocationOption
	if err := json.Unmarshal(response.Body.Bytes(), &options); err != nil {
		t.Fatalf("decode fallback country options: %v", err)
	}
	if len(options) != 1 || options[0] != (LocationOption{ID: 1, Name: "Afghanistan"}) {
		t.Fatalf("expected default country name, got %s", response.Body.String())
	}
}

func TestHandlerReturnsOnlyStateOptions(t *testing.T) {
	service := newAPI([]Country{
		{ID: 1, States: []State{{ID: 10, Name: "Badakhshan", Cities: []City{{ID: 100, Name: "Kabul"}}}}},
	})

	request := httptest.NewRequest(http.MethodGet, "/countries/1/states", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
	var options []LocationOption
	if err := json.Unmarshal(response.Body.Bytes(), &options); err != nil {
		t.Fatalf("decode state options: %v", err)
	}
	if len(options) != 1 || options[0] != (LocationOption{ID: 10, Name: "Badakhshan"}) {
		t.Fatalf("expected state options, got %s", response.Body.String())
	}
}

func TestHandlerRejectsInvalidCountryID(t *testing.T) {
	service := newAPI(nil)
	request := httptest.NewRequest(http.MethodGet, "/countries/not-a-number", nil)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestHandlerAllowsConfiguredOrigin(t *testing.T) {
	service := newAPIWithOrigins(nil, []string{"http://localhost:8080", "https://1web4you.com"})
	request := httptest.NewRequest(http.MethodOptions, "/countries", nil)
	request.Header.Set("Origin", "http://localhost:8080")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, response.Code)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8080" {
		t.Fatalf("expected allowed origin header, got %q", response.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestHandlerRejectsUnconfiguredOrigin(t *testing.T) {
	service := newAPIWithOrigins(nil, []string{"https://1web4you.com"})
	request := httptest.NewRequest(http.MethodOptions, "/countries", nil)
	request.Header.Set("Origin", "http://localhost:8080")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	response := httptest.NewRecorder()
	service.handler(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, response.Code)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("did not expect CORS headers for an unconfigured origin")
	}
}

func TestConfiguredOriginsTrimsAndIgnoresEmptyValues(t *testing.T) {
	origins := configuredOrigins(" http://localhost:8080, ,https://1web4you.com ")

	if len(origins) != 2 {
		t.Fatalf("expected two configured origins, got %d", len(origins))
	}
}
