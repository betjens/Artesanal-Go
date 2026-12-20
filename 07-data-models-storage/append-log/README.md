# Log JSON append-only

## Objetivo

Guardar cada `Record` como una linea JSON al final de un archivo y reconstruir la secuencia leyendo las lineas desde el inicio.

## Ejecucion y verificacion

```sh
go run ./07-data-models-storage/append-log
go test ./07-data-models-storage/append-log
```

Salida esperada:

```text
records: 2
```

## Como funciona

`appendRecord` abre el archivo en modo append y codifica una fila. `readRecords` recorre las filas en orden y decodifica cada una.

## Uso y arquitectura

Un log append-only es simple y permite reconstruir el estado reproduciendo registros. Este ejemplo no sincroniza el archivo con disco, no bloquea escritores concurrentes, no compacta datos y no resuelve registros incompletos. No ofrece las garantias de una base de datos.

## Errores comunes

- Tratar `Close` como confirmacion durable ante un corte de energia.
- Permitir varios escritores sin definir exclusión o formato atomico por registro.
- Dejar crecer el log indefinidamente sin compactacion o retencion.

## Relacionado

- [Modelo e indice secundario](../model-index/README.md)
- [Simulacion de transacciones](../../08-data-systems/transaction-simulation/README.md)

## Referencias

- [Paquete encoding/json](https://pkg.go.dev/encoding/json)
- [Acceso a bases relacionales desde Go](https://go.dev/doc/database/)
