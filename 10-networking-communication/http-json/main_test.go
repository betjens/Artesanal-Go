// ES: Pruebas unitarias del endpoint HTTP JSON /hello usando httptest sin abrir sockets de red.
// EN: Unit tests for the /hello HTTP JSON endpoint using httptest without opening network sockets.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ES: TestHelloEndpoint comprueba que una solicitud GET valida responde 200 OK con el mensaje JSON esperado.
// EN: TestHelloEndpoint verifies that a valid GET request replies 200 OK with the expected JSON message.
func TestHelloEndpoint(t *testing.T) {
	// ES: Ejecutamos GET /hello?name=Ada contra un ResponseRecorder en memoria.
	// EN: Execute GET /hello?name=Ada against an in-memory ResponseRecorder.
	request := httptest.NewRequest(http.MethodGet, "/hello?name=Ada", nil)
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)

	// ES: Validamos codigo HTTP 200 y decodificamos el cuerpo JSON devuelto.
	// EN: Validate HTTP 200 status code and unmarshal the returned JSON body.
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

// ES: TestHelloEndpointRejectsInvalidRequest comprueba los codigos 400 Bad Request y 405 Method Not Allowed.
// EN: TestHelloEndpointRejectsInvalidRequest verifies 400 Bad Request and 405 Method Not Allowed responses.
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
