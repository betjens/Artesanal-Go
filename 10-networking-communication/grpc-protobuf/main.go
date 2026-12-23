package main

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"artesanal-go/10-networking-communication/grpc-protobuf/hellov1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const inMemoryBufSize = 1 << 20

// greeterService implementa el contrato generado hellov1.GreeterServer.
type greeterService struct {
	hellov1.UnimplementedGreeterServer
}

// SayHello valida el mensaje Protobuf entrante y devuelve codigos canonicos de gRPC ante errores.
func (greeterService) SayHello(_ context.Context, req *hellov1.HelloRequest) (*hellov1.HelloResponse, error) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	return &hellov1.HelloResponse{Message: "Hello, " + name}, nil
}

// requestIDInterceptor propaga o asigna un identificador de solicitud en los metadatos HTTP/2 de gRPC.
func requestIDInterceptor(
	ctx context.Context,
	req any,
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	reqID := "generated-rpc-id"
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 && strings.TrimSpace(vals[0]) != "" {
			reqID = strings.TrimSpace(vals[0])
		}
	}
	_ = grpc.SetHeader(ctx, metadata.Pairs("x-request-id", reqID))
	return handler(ctx, req)
}

// startInMemoryGreeter levanta un servidor y cliente gRPC reales conectados por bufconn en memoria
// (cero sockets TCP del sistema operativo, ideal para demos locales y pruebas deterministas).
func startInMemoryGreeter() (hellov1.GreeterClient, func(), error) {
	listener := bufconn.Listen(inMemoryBufSize)
	server := grpc.NewServer(grpc.UnaryInterceptor(requestIDInterceptor))
	hellov1.RegisterGreeterServer(server, greeterService{})

	go func() {
		_ = server.Serve(listener)
	}()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		server.Stop()
		_ = listener.Close()
		return nil, nil, err
	}

	cleanup := func() {
		_ = conn.Close()
		server.GracefulStop()
		_ = listener.Close()
	}
	return hellov1.NewGreeterClient(conn), cleanup, nil
}

func main() {
	client, cleanup, err := startInMemoryGreeter()
	if err != nil {
		fmt.Println("start gRPC:", err)
		return
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &hellov1.HelloRequest{Name: "Ada"})
	if err != nil {
		fmt.Println("rpc error:", err)
		return
	}
	fmt.Println("grpc response:", resp.GetMessage())
}
