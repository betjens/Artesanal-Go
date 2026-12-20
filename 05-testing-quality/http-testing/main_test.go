package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGreetingEndpoint integra el mux, la validacion HTTP y la regla greet.
func TestGreetingEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/hello?name=Ada", nil)
	response := httptest.NewRecorder()

	newHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Body.String(); got != "Hello, Ada" {
		t.Fatalf("body = %q, want %q", got, "Hello, Ada")
	}
}

// TestGreetingEndpointRejectsInvalidRequests comprueba los limites del endpoint.
func TestGreetingEndpointRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "missing name", method: http.MethodGet, path: "/hello", want: http.StatusBadRequest},
		{name: "unsupported method", method: http.MethodPost, path: "/hello?name=Ada", want: http.StatusMethodNotAllowed},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response := httptest.NewRecorder()

			newHandler().ServeHTTP(response, request)

			if response.Code != test.want {
				t.Errorf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}
