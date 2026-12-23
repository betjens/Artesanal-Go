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

// TestProtobufBinaryRoundtrip verifica serializacion binaria compacta y determinismo de campos.
func TestProtobufBinaryRoundtrip(t *testing.T) {
	original := &hellov1.HelloRequest{Name: "Artesanal Go"}
	wireBytes, err := proto.Marshal(original)
	if err != nil {
		t.Fatalf("proto.Marshal error: %v", err)
	}
	if len(wireBytes) == 0 {
		t.Fatal("expected non-empty protobuf wire payload")
	}

	var decoded hellov1.HelloRequest
	if err := proto.Unmarshal(wireBytes, &decoded); err != nil {
		t.Fatalf("proto.Unmarshal error: %v", err)
	}
	if decoded.GetName() != "Artesanal Go" {
		t.Fatalf("decoded.GetName() = %q, want %q", decoded.GetName(), "Artesanal Go")
	}
}

// TestGRPCUnaryOverBufconnMetadataAndStatusCodes verifica llamada RPC, interceptor y codigos canonicos en memoria.
func TestGRPCUnaryOverBufconnMetadataAndStatusCodes(t *testing.T) {
	client, cleanup, err := startInMemoryGreeter()
	if err != nil {
		t.Fatalf("startInMemoryGreeter error: %v", err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 1. Llamada valida propagando metadata entrante y recibiendo cabecera del interceptor.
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

	// 2. Entrada vacia: debe devolver codes.InvalidArgument en vez de error generico Unknown.
	_, err = client.SayHello(ctx, &hellov1.HelloRequest{Name: "   "})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code(err) = %v, want %v (err=%v)", status.Code(err), codes.InvalidArgument, err)
	}
}
