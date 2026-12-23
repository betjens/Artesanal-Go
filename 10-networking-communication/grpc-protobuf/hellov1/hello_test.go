package hellov1

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestGeneratedTypesNilSafetyResetAndUnimplementedServer verifica contratos auxiliares de hellov1.
func TestGeneratedTypesNilSafetyResetAndUnimplementedServer(t *testing.T) {
	var nilReq *HelloRequest
	var nilResp *HelloResponse
	if nilReq.GetName() != "" || nilResp.GetMessage() != "" {
		t.Fatal("nil getters must return empty string")
	}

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

	var unimpl UnimplementedGreeterServer
	_, err := unimpl.SayHello(context.Background(), &HelloRequest{Name: "Ada"})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("UnimplementedGreeterServer code = %v, want Unimplemented", status.Code(err))
	}
}
