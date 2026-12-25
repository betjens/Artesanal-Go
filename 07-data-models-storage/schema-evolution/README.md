# Codificación y evolución de esquemas (`schema-evolution`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En cualquier sistema de larga vida, despliegues graduales (*rolling upgrades*) hacen que instancias con código antiguo (**V1**) e instancias con código nuevo (**V2**) coexistan leyendo y escribiendo en la misma base de datos o cola de mensajes. Según **Libro 05 (*Designing Data-Intensive Applications*, Cap. 05)**, evolucionar sin caídas exige mantener dos propiedades simétricas:
- **Compatibilidad hacia atrás (*Backward Compatibility*):** el código nuevo (`V2`) puede leer datos escritos por código antiguo (`V1`).
- **Compatibilidad hacia adelante (*Forward Compatibility*):** el código antiguo (`V1`) puede leer datos escritos por código nuevo (`V2`) sin romperse ni destruir campos futuros.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Backward Compatibility (`DecodeAsV2`):** `OrderEventV2` añade el campo opcional `Currency`. Al leer un registro histórico `V1` donde `"currency"` no existe, asigna un valor predeterminado determinista (`"USD"`).
2. **Forward Compatibility y la trampa de *Read-Modify-Write* (`DecodeAsV1PreservingUnknown` / `EncodeV1PreservingUnknown`):**
   - Por defecto `json.Unmarshal` ignora campos desconocidos (a diferencia de las fronteras de validación de entrada de usuario con `DisallowUnknownFields`). Eso permite que `V1` lea un mensaje `V2` sin fallar.
   - **El peligro oculto (*DDIA Cap. 05 — Dataflow through databases*):** si el nodo antiguo `V1` lee un registro `V2` de la base de datos en su struct `OrderEventV1`, modifica `AmountCents` y sobrescribe la fila serializando solo `OrderEventV1`, **¡borra silenciosamente el campo `"currency"` que había escrito `V2`!**
   - Capturar los campos desconocidos en `map[string]json.RawMessage` y reinyectarlos al serializar preserva los datos futuros intactos.

## 3. Casos de uso

- **Compatibilidad hacia atrás (*Backward Compatibility*, `V2` lee `V1`):** consumidores de facturación o auditoría que reprocesan eventos históricos de hace meses desde un commit log o data lake aplicando valores predeterminados seguros (`Currency = "USD"`) cuando faltan campos nuevos.
- **Compatibilidad hacia adelante en *rolling upgrades* (`V1` tolera `V2`):** despliegues graduales en Kubernetes o clientes móviles de actualización lenta que siguen consumiendo mensajes producidos por pods `V2` recién desplegados sin estrellarse por `DisallowUnknownFields`.
- **Preservación de campos desconocidos en ciclos *Read-Modify-Write* (`json.RawMessage`):** workers `V1` que leen un documento escrito por `V2`, actualizan un atributo propio y guardan de vuelta el registro reinyectando los campos no reconocidos para no amputar silenciosamente datos de la nueva versión.

## 4. Pensamiento arquitectónico: Frontera externa vs Almacenamiento interno

Observa la diferencia deliberada de diseño en el repositorio:
- **En una frontera HTTP de entrada de usuario ([notes-api](../../11-web-development/notes-api/README.md)):** activamos `DisallowUnknownFields()` para avisar inmediatamente al cliente si escribió mal `"titel"` en lugar de `"title"`.
- **En mensajes entre servicios o registros almacenados que evolucionan (`schema-evolution` / [grpc-protobuf](../../10-networking-communication/grpc-protobuf/README.md)):** **NO** se activa `DisallowUnknownFields()`, porque impediría desplegar un productor `V2` con un campo nuevo antes de actualizar todos los consumidores `V1`.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: activar DisallowUnknownFields() en un consumidor de eventos Kafka/broker:
// en cuanto el productor añade un campo opcional nuevo en V2, ¡todos los consumidores V1 se estrellan!

// INCORRECTO 2: cambiar el tipo de un campo existente (`"amount": 1500` -> `"amount": "15.00"`) o renombrarlo sin transición.

// CORRECTO: añadir únicamente campos opcionales con defaults claros y preservar campos desconocidos al reescribir.
```

### Errores frecuentes
- Añadir un campo nuevo como `REQUIRED` obligatorio sin valor por defecto y desplegar lectores/escritores a la vez.
- Usar formatos binarios específicos de un único lenguaje (`encoding/gob` de Go, `pickle` de Python, Java Serialization) cuando los datos deben sobrevivir años o leerse desde otros servicios.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Aplicar reglas de evolución compatible:** en todo esquema de base de datos, evento de cola, archivo `.proto` y contrato público JSON.
- **Cuando sea inevitable un cambio incompatible:** publica una nueva versión explícita de endpoint o tópico (`/v2/orders` o `hello.v2`) manteniendo una ventana de migración dual.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/schema-evolution
go test -v -cover ./07-data-models-storage/schema-evolution
```

Salida esperada:

```text
backward-currency=USD forward-preserved-currency=MXN
```

*(En `main` el segundo caso usa `"EUR"`, imprimiendo `backward-currency=USD forward-preserved-currency=EUR`).*

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [gRPC y Protocol Buffers](../../10-networking-communication/grpc-protobuf/README.md) y [Log JSON append-only](../append-log/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 05 (*Data Encoding & Evolution: backward & forward compatibility, dataflow through databases and services*).
  - **Libro 03 — *Distributed Services with Go***: Cap. 02 (*Schema-based communication*).
