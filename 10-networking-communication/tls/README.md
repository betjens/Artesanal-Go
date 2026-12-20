# TLS y mTLS

## Objetivo

El test levanta un servidor HTTPS que exige y verifica un certificado de cliente. El cliente tambien valida el certificado del servidor con una CA creada solo para el test.

## Ejecucion y verificacion

```sh
go test ./10-networking-communication/tls
```

## Como funciona

El servidor usa `tls.RequireAndVerifyClientCert` y una lista de CA confiables. El cliente presenta su certificado y valida el certificado del servidor. Los certificados son efimeros y no se guardan en el repositorio.

## Uso y arquitectura

TLS protege el canal y autentica al servidor. mTLS agrega autenticacion del cliente mediante certificados. La configuracion real debe usar una autoridad de confianza y gestionar claves fuera del codigo fuente.

## Errores comunes

- Desactivar la verificacion del certificado con `InsecureSkipVerify`.
- Aceptar cualquier certificado de cliente en lugar de verificarlo contra una CA.
- Guardar claves privadas en el repositorio.

## Relacionado

- [HTTP y JSON](../http-json/README.md)
- [gRPC y Protocol Buffers](../grpc-protobuf/README.md)

## Referencias

- [Paquete crypto/tls](https://pkg.go.dev/crypto/tls)
- [net/http](https://pkg.go.dev/net/http)
