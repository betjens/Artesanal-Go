# Arrays, slices, maps y punteros (`collections`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Go expone con transparencia la disposición en memoria de sus estructuras de datos nativas para que el desarrollador controle copias, asignaciones y mutabilidad sin sorpresas ocultas:
- **Array (`[N]T`):** secuencia de tamaño fijo en tiempo de compilación con semántica de valor pura (asignar o pasar copia todos los elementos).
- **Slice (`[]T`):** descriptor ligero de 3 palabras (`puntero`, `len`, `cap`) que apunta a un array subyacente redimensionable con `append`.
- **Map (`map[K]V`):** tabla hash asociativa que devuelve el valor cero si una clave falta y un segundo booleano (`comma ok`) para confirmar existencia.
- **Puntero (`*T`):** dirección tipada de memoria (sin aritmética de punteros) que permite compartir o mutar explícitamente una variable del llamador.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. `replaceFirst(pair [2]string, ...)` recibe una **copia completa** del array `pair`; modificar `pair[0]` dentro de la función no altera el array original en `main`.
2. `setFirst(tags []string, ...)` recibe por valor el encabezado del slice, pero ese encabezado apunta al **mismo array subyacente** del llamador, por lo que `tags[0] = value` es observable fuera.
3. `addTag(tags, tag)` retorna siempre el resultado de `append`, porque si `len == cap`, Go aloja un nuevo array de mayor capacidad y el encabezado anterior quedaría apuntando al array viejo.
4. `stockFor` utiliza `quantity, found := stock[product]` para no confundir stock agotado (`0, true`) con producto inexistente (`0, false`).
5. `increment(&quantity)` desreferencia `*value` para mutar el entero propiedad de `main`.

## 3. Casos de uso

- **Arrays de tamaño fijo (`[N]T`):** representación por valor de claves UUID (`[16]byte`) o hashes SHA-256 (`[32]byte`) comparables directamente con `==` y utilizables como claves de `map` sin asignaciones adicionales en el heap.
- **Slices dinámicos (`[]T` + `append`):** ensamblaje de lotes de eventos para inserción masiva en base de datos, paginación de respuestas REST y buffers de E/S reutilizables.
- **Maps asociativos con `comma-ok` (`val, ok := m[k]`):** cachés de catálogo o límites de tarifa donde es crítico distinguir entre un producto con stock real `0` (`0, true`) y un SKU inexistente (`0, false`).
- **Punteros explícitos (`*T`):** paso de repositorios, contadores concurrentes o structs de configuración pesada que poseen identidad única (p. ej. un `sync.Mutex` interno) o requieren mutar el estado del llamador.

## 4. Pensamiento arquitectónico y trade-offs

El aliasing de slices y maps (que también actúan como descriptores sobre almacenamiento compartido) obliga a definir **fronteras claras de propiedad**:
- Si un repositorio en memoria devuelve un slice interno directamente al exterior, el llamador podría mutar el estado privado del repositorio sin pasar por sus validaciones o mutexes.
- Los maps en Go **no son seguros para escritura concurrente**; el runtime aborta el proceso con *fatal error* ante lecturas/escrituras simultáneas sin sincronización (`sync.Mutex` / `sync.RWMutex`).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: llamar append sin capturar el slice retornado ni distinguir clave ausente en map.
func badUsage(tags []string, stock map[string]int) {
    _ = append(tags, "backend") // El nuevo elemento o nuevo array subyacente se pierde.
    if stock["missing"] == 0 {  // Ambiguo: ¿no existe el producto o su stock real es 0?
    }
}

// CORRECTO: reasignar siempre el retorno de append y verificar existencia con comma-ok.
func goodUsage(tags []string, stock map[string]int) ([]string, bool) {
    tags = append(tags, "backend")
    qty, found := stock["missing"]
    return tags, found && qty == 0
}
```

### Errores frecuentes
- Asumir que la iteración sobre un `map` tiene orden determinista (Go aleatoriza deliberadamente el orden de recorrido).
- Escribir en un `map` `nil` no inicializado con `make` o literal `map[K]V{}` (provoca `panic`; en cambio, `append` sobre un slice `nil` sí es válido).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Slice vs Array:** usa slices en casi todas las APIs; reserva arrays de tamaño fijo para buffers criptográficos (ej. `[32]byte` en tokens) o tablas constantes de tamaño conocido.
- **Valor vs Puntero:** prefiere pasar valores pequeños e inmutables por copia (más amigable con la pila y el GC); usa punteros cuando se requiera mutación compartida o identidad única (como structs que contienen un `sync.Mutex`).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./02-data-structures-memory/collections
go test -v ./02-data-structures-memory/collections
```

Salida esperada:

```text
array original: Go
tags: [go slices]
quantity: 3
book stock: 3
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Control de flujo](../../01-go-language/control-flow/README.md).
- **Siguiente paso:** [Tipos definidos y errores](../../03-types-functions-errors/typed-errors/README.md), [Contador sincronizado](../../04-concurrency/safe-counter/README.md) y [Experimentos de rendimiento](../../06-performance/experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 03 (*Composite Types & Data Structures*) y Cap. 06 (*Pointers & Memory Management*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 02 (*Slice length and capacity*, *Nil vs empty slices*, *Slice append side effects*).
