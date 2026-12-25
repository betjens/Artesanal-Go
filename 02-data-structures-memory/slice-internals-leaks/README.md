# Capacidad de slices, aliasing y fugas de memoria (`slice-internals-leaks`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

El diseño de slices en Go (`ptr`, `len`, `cap`) permite crear vistas de costo casi cero sin copiar memoria. Sin embargo, esa misma virtud genera tres de los defectos más sutiles en servicios Go de larga ejecución: **corrupción silenciosa al hacer `append` sobre un sub-slice**, **retención accidental de buffers enormes en el heap** y **fugas de objetos referenciados desde elementos descartados de un slice de punteros**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Expresión completa de slice `s[low:high:max]` (`appendOnSubsliceSafe`):**
   - Una expresión normal `sub := parent[:2]` sobre un `parent` de longitud 4 produce `len=2, cap=4`. Como aún queda capacidad libre (`cap > len`), `append(sub, 99)` **escribe `99` directamente encima de `parent[2]`**.
   - La expresión de tres índices `sub := parent[:2:2]` fija `cap = max - low = 2`. Así, el primer `append` sobre `sub` está obligado a alojar un nuevo array independiente sin tocar `parent`.
2. **Fuga por retención de capacidad (`extractHeaderDetached`):** si recibes un paquete de red de 64 KiB y guardas `packet[:4]` en memoria, el Garbage Collector no puede liberar los 64 KiB completos mientras esa vista de 4 bytes siga viva. Copiar a un slice nuevo de 4 bytes con `copy` libera los 64 KiB restantes.
3. **Fuga de punteros tras acortar un slice (`shrinkPointerSliceSafe`):** al hacer `items = items[:1]` sobre `[]*SessionPayload` de capacidad 3, las posiciones `1` y `2` del array subyacente **siguen conteniendo punteros válidos** aunque estén fuera de `len`, impidiendo que el GC recolecte esos structs. Ejecutar la función predeclarada `clear(items[keep:])` pone esos elementos a su valor cero (`nil`).
4. **Slice `nil` vs slice vacío (`encodeIDsJSON`):** `var s []int` (`nil`) no aloja memoria y cumple `len(s) == 0`; `[]int{}` tampoco tiene elementos, pero `encoding/json` serializa `nil` como `null` y `[]int{}` (o `make([]int, 0)`) como `[]`.

## 3. Casos de uso

- **Expresión de tres índices (`s[low:high:max]`):** entrega de vistas de solo lectura desde una caché en memoria hacia múltiples handlers o plugins, forzando que cualquier `append` posterior asigne un array nuevo en vez de sobrescribir silenciosamente entradas vecinas de la caché.
- **Desacople de capacidad (`make` + `copy`):** parsers de tramas TCP, Kafka o archivos WAL que extraen cabeceras de 4–16 bytes desde bloques de lectura de 64 KiB sin retener los 64 KiB completos en el heap durante toda la vida del proceso.
- **Limpieza de colas de punteros con `clear()`:** workers en memoria, *ring buffers* o gestores de conexiones WebSocket (`[]*SessionPayload`) que limpian las posiciones descartadas al encoger el slice para que el Garbage Collector libere inmediatamente las sesiones cerradas.
- **Contrato JSON entre slice `nil` y slice vacío (`[]T{}`):** endpoints REST de listado (como en [notes-api](../../11-web-development/notes-api/README.md)) que inicializan `make([]Note, 0)` para responder `[]` en lugar de `null` cuando una consulta devuelve cero resultados, cumpliendo contratos estrictos de clientes frontend y OpenAPI.

## 4. Pensamiento arquitectónico y trade-offs

- **Comprueba vacuidad siempre con `len(s) == 0`**, nunca con `s == nil`: tu código aceptará de forma transparente tanto `nil` como `[]T{}`.
- **Fronteras de API:** si devuelves una vista interna de un slice mutable y el consumidor podría llamar a `append`, devuélvela acotada con `s[a:b:b]` o clonada con `copy`.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: sub-slice sin tope de capacidad seguido de append pisa al slice original.
sub := parent[:2]
sub = append(sub, 99) // Sobrescribe parent[2]!

// INCORRECTO 2: acortar un slice de punteros sin limpiar la cola oculta para el GC.
sessions = sessions[:1] // sessions[1..cap-1] siguen retenidos en memoria.

// CORRECTO: full slice expression `parent[:2:2]` y `clear(sessions[1:])` antes de acortar.
clear(sessions[1:])
sessions = sessions[:1]
```

### Errores frecuentes
- Comprobar `if slice != nil` para saber si hay elementos (falla cuando la función anterior devolvió `[]string{}`).
- Olvidar que `copy(dst, src)` copia `min(len(dst), len(src))` elementos: si `dst` se creó con `var dst []byte` (`len == 0`), `copy` copia **0 bytes** sin devolver error.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar sub-slicing directo (`s[a:b]`):** en procesamiento efímero de solo lectura dentro de una misma función o petición corta.
- **Usar `copy` + `make`:** cuando el fragmento extraído vaya a sobrevivir mucho más tiempo que el buffer original.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./02-data-structures-memory/slice-internals-leaks
go test -v -cover ./02-data-structures-memory/slice-internals-leaks
```

Salida esperada:

```text
base=[10 20 30 40] branched=[10 20 99] nilJSON=null emptyJSON=[]
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Arrays, slices, maps y punteros](../collections/README.md).
- **Siguiente paso:** [Punteros, structs y embedding](../pointers-structs-embedding/README.md) y [Experimentos de rendimiento](../../06-performance/experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 03 (*Slice length/capacity, `copy`, full slice expressions, memory behavior*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 02 (*#20 Not understanding slice length and capacity, #22 Nil vs empty slices, #23 Checking if a slice is empty, #24 Not making slice copies correctly, #25 Unexpected side effects using slice append, #26 Slices and memory leaks*).
