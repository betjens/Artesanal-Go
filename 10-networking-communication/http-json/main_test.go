package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHelloEndpoint comprueba el metodo, status y cuerpo JSON del endpoint.
func TestHelloEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/hello?name=Ada", nil)
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body HelloResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Message != "Hello, Ada" {
		t.Fatalf("message = %q, want %q", body.Message, "Hello, Ada")
	}
}

// TestHelloEndpointRejectsInvalidRequest comprueba que falta de nombre y metodo se rechazan.
func TestHelloEndpointRejectsInvalidRequest(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   int
	}{
		{method: http.MethodGet, path: "/hello", want: http.StatusBadRequest},
		{method: http.MethodPost, path: "/hello?name=Ada", want: http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		request := httptest.NewRequest(test.method, test.path, nil)
		response := httptest.NewRecorder()
		newHandler().ServeHTTP(response, request)
		if response.Code != test.want {
			t.Errorf("status for %s %s = %d, want %d", test.method, test.path, response.Code, test.want)
		}
	}
}
