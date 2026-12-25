# Commit Log Segmentado con Índice Binario (`segmented-commit-log`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

El ejemplo básico [append-log](../append-log/README.md) muestra dos limitaciones que impiden escalarlo a un motor real como Kafka, Raft o un WAL de producción: un único archivo crece hasta agotar el disco y leer el registro $k$ obliga a recorrer las $k-1$ líneas anteriores ($O(N)$). Siguiendo **Libro 03 (*Distributed Services with Go*, Cap. 03)**, un **commit log segmentado** divide el registro en **segmentos acotados** donde cada segmento empareja un archivo de datos (`.store`) con un **archivo de índice binario de ancho fijo (`.index`)** para lecturas aleatorias en tiempo constante.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Archivo `.store` con prefijo binario de longitud:** cada registro escribe `8 bytes` big-endian con `len(payload)` seguidos de los bytes crudos del mensaje (admite cualquier payload binario o Protobuf, sin depender de saltos de línea).
2. **Archivo `.index` de 12 bytes por entrada:** por cada registro escrito en la posición `pos` del `.store`, se añade al `.index` una tupla fija `(uint32 relativeOffset, uint64 storePos)`.
   - Para leer el `offset`, basta calcular `relIndex = (offset - baseOffset) * 12` y hacer un único `ReadAt` directo en `.index` para obtener la posición exacta en `.store` (**cero escaneo secuencial**).
3. **Rotación automática de segmentos:** cuando `active.storeBytes + needed > maxSegmentBytes`, `CommitLog.Append` abre un nuevo par `<nextOffset>.store` / `<nextOffset>.index`. Los segmentos antiguos quedan inmutables (listos para políticas de retención o compactación) y `Read` localiza el segmento correspondiente mediante búsqueda binaria (`sort.Search`) en $O(\log S)$ donde $S$ es la cantidad de segmentos.

## 3. Casos de uso

- **Almacenamiento binario con prefijo de longitud (`.store`):** particiones de brokers de mensajería (estilo Kafka/NATS JetStream) y bitácoras de consenso (Raft) que persisten cargas arbitrarias Protobuf o JSON sin depender de delimitadores textuales `\n`.
- **Acceso aleatorio $O(1)$ por offset mediante índice fijo (`.index` de 12 bytes):** consumidores atrasados o réplicas seguidoras que reanudan lectura exactamente desde su último `offset` / `LSN` confirmado mediante un único `ReadAt` sin escanear gigabytes previos.
- **Rotación automática de segmentos y búsqueda binaria $O(\log S)$:** aplicación instantánea de políticas de retención por tamaño o antigüedad (TTL) eliminando archivos `.store`/`.index` cerrados e inmutables del sistema de archivos sin bloquear las escrituras en el segmento activo.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Ventajas:** combina escrituras puramente secuenciales en el segmento activo con lecturas puntuales $O(1)$ dentro del segmento y borrado rápido de históricos antiguos simplemente eliminando segmentos cerrados completos.
- **Límites explícitos frente a producción:**
  - En motores de altísimo throughput el archivo `.index` suele mapearse en memoria virtual con `mmap` (evitando syscalls `ReadAt` por consulta); aquí usamos `os.File.ReadAt`/`WriteAt` de la stdlib para máxima portabilidad multiplataforma Windows/Linux sin `unsafe` ni syscalls específicas de SO.
  - Para durabilidad estricta ante pérdida súbita de energía eléctrica, se requeriría `Sync()` periódico o por lote y suma de verificación CRC32 por registro.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: buscar un offset escaneando desde el byte 0 del archivo .store en cada petición
// o guardar todo el historial en un único archivo monolítico imposible de truncar por antigüedad.

// CORRECTO: entradas de índice de tamaño fijo (12 bytes) -> posición directa `(offset - base) * 12` + rotación por tamaño.
```

### Errores frecuentes
- Guardar offsets absolutos `uint64` en lugar de relativos `uint32` en el índice cuando los segmentos ya están acotados (desperdicia un 33 % extra en cada entrada de índice).
- No cerrar todos los descriptores `.store` y `.index` al cerrar el log (en Windows impide eliminar el directorio temporal).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** cuando el acceso principal sea secuencial o por número de offset monotónico.
- **Evitarlo como índice único** cuando necesites buscar por claves arbitrarias de negocio (`"user-42"`): en ese caso necesitas un motor clave-valor como [LSM-Tree o B-Tree](../lsm-vs-btree/README.md).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/segmented-commit-log
go test -v -cover ./07-data-models-storage/segmented-commit-log
```

Salida esperada:

```text
segments=3 offset1=order-paid
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Log JSON append-only](../append-log/README.md).
- **Siguiente paso:** [LSM-Tree vs B-Tree](../lsm-vs-btree/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 03 (*Logs & Storage: log structure, records, segments, indexing, reading & writing*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 04 (*Log-structured storage & segment compaction*).
