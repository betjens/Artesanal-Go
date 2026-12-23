// ES: Pruebas HTTP en memoria con net/http/httptest sin abrir puertos de red reales.
// EN: In-memory HTTP handler tests using net/http/httptest without binding real network ports.
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ES: TestGreetingEndpoint integra el enrutador, la validación de entrada y la respuesta de saludo.
// EN: TestGreetingEndpoint exercises routing, input validation, and the greeting response body.
func TestGreetingEndpoint(t *testing.T) {
	// ES: Construye una petición sintética y un grabador de respuesta en memoria.
	// EN: Create a synthetic HTTP request and an in-memory response recorder.
	request := httptest.NewRequest(http.MethodGet, "/hello?name=Ada", nil)
	response := httptest.NewRecorder()

	newHandler().ServeHTTP(response, request)

	// ES: Verifica código de estado 200 OK y cuerpo exacto generado por greet.
	// EN: Assert HTTP 200 OK status code and exact body produced by greet.
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Body.String(); got != "Hello, Ada" {
		t.Fatalf("body = %q, want %q", got, "Hello, Ada")
	}
}

// ES: TestGreetingEndpointRejectsInvalidRequests verifica los códigos de error ante parámetros o métodos inválidos.
// EN: TestGreetingEndpointRejectsInvalidRequests verifies error status codes for missing parameters or disallowed methods.
func TestGreetingEndpointRejectsInvalidRequests(t *testing.T) {
	// ES: Define una tabla de casos borde con el código HTTP esperado para cada fallo.
	// EN: Define a table of edge cases paired with the expected HTTP status code.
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
