# Strings, runas y UTF-8 (`strings-runes-utf8`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En Go un `string` es una **secuencia inmutable de bytes arbitrarios** (un descriptor de 2 palabras: puntero a bytes y longitud en bytes), convencionalmente codificada en **UTF-8**. Como UTF-8 usa longitud variable (de 1 a 4 bytes por punto de código Unicode o `rune`), confundir **bytes** con **caracteres** provoca truncados corruptos, validaciones erróneas y fugas sutiles de memoria.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **`len(s)` vs `utf8.RuneCountInString(s)` (`textStats`):** en `"Café ☕"`, `len` devuelve `9` bytes (`'é'` usa 2 bytes, `'☕'` usa 3 bytes), mientras que `RuneCountInString` cuenta `6` runas.
2. **Indexación `s[i]` vs iteración `for idx, r := range s` (`firstRunes`):** `s[i]` accede al **byte** `i`; en cambio, `for byteIndex, r := range s` decodifica una runa UTF-8 completa por paso y avanza `byteIndex` según el ancho en bytes de esa runa, permitiendo cortar `text[:byteIndex]` en fronteras UTF-8 válidas sin alojar `[]rune(text)`.
3. **`strings.TrimSuffix` vs `strings.TrimRight` (`stripExtension`):** `TrimRight(s, cutset)` elimina *cualquier carácter presente en el conjunto* desde la derecha (`stripExtensionBad("catalogo.go", ".go")` produce `"catal"` porque `'o'` y `'g'` están en `".go"`). `TrimSuffix` elimina únicamente la subcadena exacta.
4. **Fuga por subcadena y `strings.Clone` (`extractPrefixDetached`):** una expresión `large[:20]` comparte el mismo bloque de memoria subyacente que `large`; si guardas ese prefijo en una caché de larga vida, impides que el GC libere un payload original de varios megabytes. `strings.Clone` copia solo el prefijo en memoria independiente.

## 3. Casos de uso

- **Validación de longitud en APIs multilingües (`utf8.RuneCountInString`):** verificación de límites humanos de caracteres (p. ej. títulos de máximo 120 caracteres en [API REST de notas](../../11-web-development/notes-api/README.md)) sin penalizar nombres con tildes, eñes, emojis o ideogramas CJK frente a `len(s)`.
- **Truncado seguro en fronteras UTF-8 (`for idx := range s`):** generación de resúmenes, vistas previas de búsqueda o notificaciones *push* cortando exactamente antes del límite de puntos de código sin partir secuencias multibyte ni producir bytes UTF-8 inválidos (``).
- **Limpieza exacta de prefijos y extensiones (`strings.TrimSuffix`):** normalización de rutas de objetos S3, nombres de archivos `.tar.gz` o sufijos DNS `.svc.cluster.local` sin comer caracteres válidos de la raíz como ocurriría por error con `strings.TrimRight`.
- **Desacople de memoria en cachés de larga vida (`strings.Clone`):** extracción de `tenant_id`, códigos de país o cabeceras de ruteo desde payloads JSON/logs de varios megabytes sin impedir que el Garbage Collector libere el documento original completo.

## 4. Pensamiento arquitectónico y trade-offs

- **No conviertas a `[]rune(s)` innecesariamente:** convertir un `string` a `[]rune` asigna un nuevo slice de enteros de 32 bits (`int32`) en el heap. Recorrer con `for i, r := range s` decodifica al vuelo con `0` asignaciones de memoria.
- Valida entradas binarias externas con `utf8.ValidString` cuando tu contrato exija texto UTF-8 válido.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: truncar texto de usuario por bytes `s[:3]`, partiendo una runa multibyte ('ñ').
bad := "piñata"[:3] // Produce bytes UTF-8 inválidos (`utf8.ValidString(bad) == false`).

// INCORRECTO 2: usar TrimRight pensando que quita un sufijo.
badName := strings.TrimRight("catalogo.go", ".go") // Devuelve "catal" en vez de "catalogo".

// CORRECTO: cortar en frontera de runa con `range` + `strings.Clone` y usar `strings.TrimSuffix`.
goodName := strings.TrimSuffix("catalogo.go", ".go")
```

### Errores frecuentes
- Validar límites de formularios con `len(title) <= 200` rechazando injustamente textos con tildes, eñes o CJK.
- Retener en mapas globales pequeñas subcadenas extraídas de buffers grandes sin `strings.Clone`.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar operaciones por bytes (`len`, `strings.IndexByte`):** cuando trabajes con delimitadores ASCII puros (`'/'`, `'='`, `':'`, `'\n'`), pues en UTF-8 ningún byte ASCII aparece jamás dentro de una secuencia multibyte.
- **Usar `range` / `unicode/utf8`:** cuando necesites contar, validar o recortar puntos de código humanos.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/strings-runes-utf8
go test -v -cover ./01-go-language/strings-runes-utf8
```

Salida esperada:

```text
sample="Café ☕" bytes=9 runes=6 prefix="Café" file="catalogo"
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Control de flujo](../control-flow/README.md).
- **Siguiente paso:** [Experimentos de rendimiento (strings)](../../06-performance/experiments/README.md) y [API REST de notas](../../11-web-development/notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 02 y Cap. 03 (*Strings, Runes and bytes manipulation*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 04 (*#36 Not understanding the concept of a rune, #37 Inaccurate string iteration, #38 Misusing trim functions, #41 Substrings and memory leaks*).
