// ES: Pruebas unitarias de serializacion binaria Protobuf, llamadas gRPC sobre bufconn, metadatos y codigos de error.
// EN: Unit tests for Protobuf binary serialization, gRPC calls over bufconn, metadata headers, and status codes.
package main

import (
	"context"
	"testing"
	"time"

	"artesanal-go/10-networking-communication/grpc-protobuf/hellov1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// ES: TestProtobufBinaryRoundtrip verifica la codificacion y decodificacion binaria compacta de mensajes Protobuf.
// EN: TestProtobufBinaryRoundtrip verifies compact binary marshaling and unmarshaling of Protobuf messages.
func TestProtobufBinaryRoundtrip(t *testing.T) {
	// ES: Serializamos HelloRequest a formato wire binario y comprobamos que no sea vacio.
	// EN: Marshal HelloRequest to binary wire format and verify the payload is non-empty.
	original := &hellov1.HelloRequest{Name: "Artesanal Go"}
	wireBytes, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("proto.Marshal error: %v", err)
	}
	if len(wireBytes) == 0 {
		t.Fatal("expected non-empty protobuf wire payload")
	}

	// ES: Deserializamos los bytes en una estructura limpia y confirmamos integridad del campo Name.
	// EN: Unmarshal the bytes into a fresh struct and confirm Name field integrity.
	var decoded hellov1.HelloRequest
	if err := proto.Unmarshal(wireBytes, &decoded); err != nil {
		t.Fatalf("proto.Unmarshal error: %v", err)
	}
	if decoded.GetName() != "Artesanal Go" {
		t.Fatalf("decoded.GetName() = %q, want %q", decoded.GetName(), "Artesanal Go")
	}
}

// ES: TestGRPCUnaryOverBufconnMetadataAndStatusCodes verifica RPC unario, eco de metadatos y codigo InvalidArgument.
// EN: TestGRPCUnaryOverBufconnMetadataAndStatusCodes verifies unary RPC, metadata echoing, and InvalidArgument status.
func TestGRPCUnaryOverBufconnMetadataAndStatusCodes(t *testing.T) {
	client, cleanup, err := startInMemoryGreeter()
	if err != nil {
		t.Fatalf("startInMemoryGreeter error: %v", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// ES: 1. Llamada valida enviando x-request-id saliente y capturando las cabeceras devueltas por el interceptor.
	// EN: 1. Valid call attaching outgoing x-request-id metadata and capturing headers returned by the interceptor.
	outCtx := metadata.AppendToOutgoingContext(ctx, "x-request-id", "req-42")
	var respHeader metadata.MD
	resp, err := client.SayHello(outCtx, &hellov1.HelloRequest{Name: "  Ada  "}, grpc.Header(&respHeader))
	if err != nil {
		t.Fatalf("SayHello valid call error: %v", err)
	}
	if resp.GetMessage() != "Hello, Ada" {
		t.Fatalf("SayHello message = %q, want %q", resp.GetMessage(), "Hello, Ada")
	}
	if ids := respHeader.Get("x-request-id"); len(ids) != 1 || ids[0] != "req-42" {
		t.Fatalf("response header x-request-id = %v, want [req-42]", ids)
	}

	// ES: 2. Un nombre en blanco debe producir codes.InvalidArgument en lugar de un error generico.
	// EN: 2. A whitespace-only name must yield codes.InvalidArgument rather than a generic error.
	_, err = client.SayHello(ctx, &hellov1.HelloRequest{Name: "   "})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code(err) = %v, want %v (err=%v)", status.Code(err), codes.InvalidArgument, err)
	}
}
