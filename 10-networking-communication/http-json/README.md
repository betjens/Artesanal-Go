# HTTP y JSON

## Objetivo

Un endpoint `GET /hello` valida el nombre de consulta y devuelve un objeto JSON con status HTTP explicito.

## Ejecucion y verificacion

```sh
go run ./10-networking-communication/http-json
go test ./10-networking-communication/http-json
```

Con el servidor activo, solicita `http://localhost:8082/hello?name=Ada`; la respuesta JSON contiene `{"message":"Hello, Ada"}`.

## Uso y arquitectura

HTTP define el transporte, el metodo y el status. JSON define la representacion del cuerpo. El handler mantiene la validacion de entrada cerca del limite de red y devuelve tipos HTTP concretos para peticiones invalidas.

## Errores comunes

- No cerrar el cuerpo de una respuesta en el cliente.
- Devolver status de exito para una entrada invalida.
- Confundir una ruta HTTP con una garantia de entrega o reintento.

## Relacionado

- [gRPC y Protocol Buffers](../grpc-protobuf/README.md)
- [TLS y mTLS](../tls/README.md)

## Referencias

- [Paquete net/http](https://pkg.go.dev/net/http)
- [Paquete httptest](https://pkg.go.dev/net/http/httptest)
