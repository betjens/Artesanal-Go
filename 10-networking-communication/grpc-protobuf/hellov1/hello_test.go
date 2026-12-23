// ES: Pruebas unitarias del paquete hellov1 verificando receptores nil, Reset y el servidor base UnimplementedGreeterServer.
// EN: Unit tests for package hellov1 verifying nil-receiver getters, Reset, and base UnimplementedGreeterServer behavior.
package hellov1

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ES: TestGeneratedTypesNilSafetyResetAndUnimplementedServer comprueba seguridad ante nil, limpieza con Reset y codigo Unimplemented.
// EN: TestGeneratedTypesNilSafetyResetAndUnimplementedServer verifies nil safety, Reset clearing, and Unimplemented status code.
func TestGeneratedTypesNilSafetyResetAndUnimplementedServer(t *testing.T) {
	// ES: Los getters sobre punteros nil deben devolver cadena vacia sin provocar panic.
	// EN: Getters called on nil message pointers must return empty strings without panicking.
	var nilReq *HelloRequest
	var nilResp *HelloResponse
	if nilReq.GetName() != "" || nilResp.GetMessage() != "" {
		t.Fatal("nil getters must return empty string")
	}

	// ES: Verificamos String() y Reset() tanto en HelloRequest como en HelloResponse.
	// EN: Verify String() formatting and Reset() state clearing on both HelloRequest and HelloResponse.
	req := &HelloRequest{Name: "Ada"}
	if req.String() == "" {
		t.Fatal("expected non-empty proto String()")
	}
	req.Reset()
	if req.GetName() != "" {
		t.Fatalf("after Reset(), GetName() = %q, want empty", req.GetName())
	}

	resp := &HelloResponse{Message: "Hola"}
	_ = resp.String()
	resp.Reset()
	if resp.GetMessage() != "" {
		t.Fatalf("after Reset(), GetMessage() = %q, want empty", resp.GetMessage())
	}

	// ES: El servidor embebido por defecto debe responder con codes.Unimplemented para compatibilidad hacia adelante.
	// EN: The default embedded server stub must reply with codes.Unimplemented for forward compatibility.
	var unimpl UnimplementedGreeterServer
	_, err := unimpl.SayHello(context.Background(), &HelloRequest{Name: "Ada"})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("UnimplementedGreeterServer code = %v, want Unimplemented", status.Code(err))
	}
}
