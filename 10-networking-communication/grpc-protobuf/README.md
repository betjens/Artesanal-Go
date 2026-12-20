# gRPC y Protocol Buffers

## Objetivo

`hello.proto` define el servicio, el request y el response. gRPC usa el contrato para generar codigo cliente y servidor en Go; Protocol Buffers serializa los mensajes.

## Generacion

Instala `protoc`, `protoc-gen-go` y `protoc-gen-go-grpc` segun la guia oficial. Desde esta carpeta, genera los tipos y stubs con:

```sh
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative hello.proto
```

La generacion requiere herramientas externas y no se ejecuta en este repositorio base. El archivo `.proto` es el contrato compartido.

## Uso y arquitectura

El contrato separa el esquema de mensajes de la implementacion cliente/servidor y permite generar stubs en varios lenguajes. Antes de cambiar campos, considera compatibilidad con los mensajes ya serializados y clientes desplegados.

## Errores comunes

- Editar el codigo generado en lugar del archivo `.proto`.
- Cambiar numeros de campo usados por mensajes existentes.
- Confundir una definicion RPC con una garantia de entrega exactamente una vez.

## Relacionado

- [HTTP y JSON](../http-json/README.md)
- [TLS y mTLS](../tls/README.md)

## Referencias

- [Tutorial oficial gRPC para Go](https://grpc.io/docs/languages/go/basics/)
- [Tutorial oficial Protocol Buffers para Go](https://protobuf.dev/getting-started/gotutorial/)
