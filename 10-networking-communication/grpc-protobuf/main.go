// ES: Paquete main que demuestra un servicio gRPC con Protobuf, interceptor de metadatos y transporte bufconn en memoria.
// EN: Package main demonstrating a gRPC service with Protobuf, metadata interceptor, and in-memory bufconn transport.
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

// ES: inMemoryBufSize define la capacidad de 1 MiB para el pipe HTTP/2 en memoria de bufconn.
// EN: inMemoryBufSize defines the 1 MiB buffer capacity for bufconn's in-memory HTTP/2 pipe.
const inMemoryBufSize = 1 << 20

// ES: greeterService implementa la interfaz generada hellov1.GreeterServer.
// EN: greeterService implements the generated hellov1.GreeterServer interface.
type greeterService struct {
	hellov1.UnimplementedGreeterServer
}

// ES: SayHello valida el mensaje Protobuf recibido y retorna codigos de estado canonicos de gRPC ante errores.
// EN: SayHello validates the incoming Protobuf message and returns canonical gRPC status codes on invalid input.
func (greeterService) SayHello(_ context.Context, req *hellov1.HelloRequest) (*hellov1.HelloResponse, error) {
	// ES: Normalizamos espacios y rechazamos nombres vacios con codes.InvalidArgument.
	// EN: Trim whitespace and reject blank names with codes.InvalidArgument.
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	return &hellov1.HelloResponse{Message: "Hello, " + name}, nil
}

// ES: requestIDInterceptor propaga o genera la cabecera x-request-id en los metadatos HTTP/2 de cada llamada unaria.
// EN: requestIDInterceptor propagates or generates the x-request-id header in the HTTP/2 metadata of each unary call.
func requestIDInterceptor(
	ctx context.Context,
	req any,
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	// ES: Extraemos x-request-id del contexto entrante o asignamos un identificador por defecto.
	// EN: Extract x-request-id from incoming context metadata or fall back to a generated identifier.
	reqID := "generated-rpc-id"
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 && strings.TrimSpace(vals[0]) != "" {
			reqID = strings.TrimSpace(vals[0])
		}
	}
	_ = grpc.SetHeader(ctx, metadata.Pairs("x-request-id", reqID))
	return handler(ctx, req)
}

// ES: startInMemoryGreeter levanta un servidor y cliente gRPC reales conectados sobre bufconn sin abrir puertos TCP.
// EN: startInMemoryGreeter boots a real gRPC server and client wired over bufconn without binding OS TCP ports.
func startInMemoryGreeter() (hellov1.GreeterClient, func(), error) {
	// ES: Creamos el listener en memoria, registramos el interceptor unario e iniciamos el bucle Serve.
	// EN: Create the in-memory listener, register the unary interceptor, and launch the Serve loop.
	listener := bufconn.Listen(inMemoryBufSize)
	server := grpc.NewServer(grpc.UnaryInterceptor(requestIDInterceptor))
	hellov1.RegisterGreeterServer(server, greeterService{})

	go func() {
		_ = server.Serve(listener)
	}()

	// ES: Configuramos el cliente gRPC usando un dialer personalizado que conecta directamente al bufconn.
	// EN: Configure the gRPC client using a custom context dialer connected directly to bufconn.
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

	// ES: Devolvemos el stub tipado junto con una funcion de cierre ordenado para cliente y servidor.
	// EN: Return the typed client stub paired with an orderly teardown function for client and server.
	cleanup := func() {
		_ = conn.Close()
		server.GracefulStop()
		_ = listener.Close()
	}
	return hellov1.NewGreeterClient(conn), cleanup, nil
}

// ES: main ejecuta una llamada RPC unaria completa con deadline explicito sobre el canal en memoria.
// EN: main executes a complete unary RPC call with an explicit deadline over the in-memory channel.
func main() {
	// ES: Iniciamos el par cliente-servidor en memoria y aseguramos su liberacion al salir.
	// EN: Start the in-memory client-server pair and ensure cleanup on exit.
	client, cleanup, err := startInMemoryGreeter()
	if err != nil {
		fmt.Println("start gRPC:", err)
		return
	}
	defer cleanup()

	// ES: Invocamos SayHello con un timeout de contexto de 2 segundos.
	// EN: Invoke SayHello bounded by a 2-second context timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &hellov1.HelloRequest{Name: "Ada"})
	if err != nil {
		fmt.Println("rpc error:", err)
		return
	}
	fmt.Println("grpc response:", resp.GetMessage())
}
