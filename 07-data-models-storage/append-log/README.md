# Log JSON append-only (`append-log`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Un **log append-only** es la estructura de persistencia más simple y fundamental de los sistemas de almacenamiento: en lugar de sobrescribir registros en su sitio (*in-place*), cada evento o cambio se añade secuencialmente al final de un archivo. Este patrón sustenta los *Write-Ahead Logs* (WAL) de bases relacionales, motores LSM-Tree y brokers de eventos distribuidos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **Escritura secuencial (`appendRecord`):** abre el archivo con `os.O_APPEND|os.O_CREATE|os.O_WRONLY` y codifica un objeto JSON terminado en salto de línea (formato JSON Lines / `.jsonl`), comprobando explícitamente tanto el error de serialización como el de `file.Close()`.
- **Reconstrucción por reproducción (`readRecords`):** recorre el archivo desde el offset 0 con `bufio.Scanner` y decodifica cada línea en orden cronológico estricto para reconstruir la secuencia.

## 3. Casos de uso

- **Bitácoras de auditoría inmutables (`os.O_APPEND`):** registro cronológico de acciones administrativas, cambios de permisos o eventos financieros donde ninguna entrada histórica se sobrescribe *in-place*.
- **Recuperación de estado por reproducción (*WAL replay*):** reconstrucción determinista de proyecciones en memoria, colas locales de trabajo o contadores al reiniciar un proceso leyendo `.jsonl` desde el offset `0`.
- **Cola local (*spool*) con cierre verificado:** agentes de borde o herramientas CLI que persisten lotes de eventos en disco mientras la red está caída, validando explícitamente tanto el error de serialización como el vaciado de buffers en `file.Close()`.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Ventajas:** escrituras secuenciales rápidas, historial completo de eventos y simplicidad conceptual.
- **Límites explícitos de este ejemplo frente a una base de datos real:**
  1. **Sin durabilidad ante caída eléctrica (`fsync`):** `file.Close()` vacía buffers hacia el kernel, pero sin `file.Sync()` el sistema operativo puede mantener páginas en caché volátil.
  2. **Sin concurrencia multiproceso/multigoroutine:** varios escritores simultáneos requieren exclusión (`sync.Mutex` / file lock) y framing con longitud/checksum (CRC) para detectar escrituras truncadas a mitad de línea.
  3. **Lectura $O(N)$ y crecimiento ilimitado:** sin índice de offsets, rotación por segmentos ni compactación (*log compaction*), el disco y el tiempo de arranque crecen indefinidamente (estos mecanismos se abordan en el Hito 5).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: ignorar el error de file.Close() al escribir con defer file.Close().
func appendBad(path string, r Record) error {
    f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
    if err != nil {
        return err
    }
    defer f.Close() // En escrituras, Close() puede fallar al vaciar buffers y el error se pierde.
    return json.NewEncoder(f).Encode(r)
}

// CORRECTO: capturar tanto el error de escritura como el de cierre.
encodeErr := json.NewEncoder(file).Encode(record)
closeErr := file.Close()
if encodeErr != nil {
    return encodeErr
}
return closeErr
```

### Errores frecuentes
- Confundir un archivo JSONL sin `Sync()` ni checksums con almacenamiento ACID tolerante a cortes bruscos.
- Leer líneas enormes con `bufio.Scanner` por defecto (límite inicial de 64 KB por token) sin configurar `scanner.Buffer` cuando los registros pueden superar ese tamaño.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** para entender el núcleo de un commit log o persistir secuencias pequeñas y auditables en herramientas locales.
- **Evitarlo:** cuando necesites búsquedas puntuales rápidas sin cargar todo el historial (combínalo con un índice en memoria como [model-index](../model-index/README.md) o un índice binario de offsets).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/append-log
go test -v -cover ./07-data-models-storage/append-log
```

Salida esperada:

```text
records: 2
```

*(Tanto `main` como los tests usan archivos temporales que se limpian automáticamente sin dejar residuos en el repositorio).*

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Modelo e índice secundario](../model-index/README.md) y [Simulación de transacciones](../../08-data-systems/transaction-simulation/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 03 (*Logs & Storage*: commit logs, append-only logs, persistence).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 04 (*Log-structured storage*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 06 y Cap. 09 (*Deferred error handling / Resource cleanup on Close*).
  - **Libro 07 — *Cloud Native Go***: Cap. 5 (*Transaction logs & File-based persistence*).
