# Tipos definidos, error wrapping y errores estructurados (`typed-errors`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Tratar los errores como valores explícitos permite construir cadenas ricas de diagnóstico sin perder la identidad programática de la causa raíz. Go articula este diseño mediante tres piezas complementarias:
- **Errores centinela (`errors.New`):** valores constantes que señalan una condición concreta (`ErrInvalidAge`, `ErrEmptyName`).
- **Tipos de error personalizados (`*ValidationError`):** structs que adjuntan metadatos estructurados (`Field`) e implementan `Unwrap() error`.
- **Wrapping simple y múltiple (`fmt.Errorf("%w")` y `errors.Join`):** envuelven una o varias causas formando un árbol inspeccionable con **`errors.Is`** y **`errors.As`**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. `NewAge(-1)` devuelve `&ValidationError{Field: "age", Err: ErrInvalidAge}`. Gracias a `Unwrap()`, el llamador puede tanto preguntar `errors.Is(err, ErrInvalidAge)` como extraer el campo exacto con `var v *ValidationError; errors.As(err, &v)`.
2. `NewProfile` acumula todos los fallos de entrada con `errors.Join(errs...)` y añade contexto de operación con `fmt.Errorf("create profile: %w", ...)`: una sola llamada informa al usuario de todos los campos inválidos manteniendo compatibilidad con `errors.Is`.
3. `exportProfile` usa un **valor de retorno con nombre `(err error)`** junto a `defer func() { err = errors.Join(err, wc.Close()) }()` para garantizar que un fallo al vaciar buffers durante `Close()` nunca se pierda en silencio.

## 3. Casos de uso

- **Tipos definidos contra *primitive obsession* (`Age`, `AccountID`, `Cents`):** firmas de dominio que impiden intercambiar accidentalmente un `userID` con un `orderID` o centavos con dólares en tiempo de compilación.
- **Errores centinela e inspección con `errors.Is`:** ramificación determinista en capas de transporte (`ErrNotFound` -> HTTP `404`, `ErrConflict` -> HTTP `409`) aunque las capas intermedias hayan añadido contexto operativo con `fmt.Errorf("repo: %w", err)`.
- **Errores estructurados con `errors.As` (`*ValidationError`):** extracción del nombre exacto del campo inválido, código de error de negocio o cabecera `Retry-After` para construir respuestas RFC 7807 (*Problem Details*) en APIs REST/gRPC.
- **Agregación con `errors.Join` y cierre diferido verificable:** validación simultánea de todos los campos de un formulario en un solo viaje de red, y unión del error de escritura con `wc.Close()` en exportadores de archivos/streams para no perder fallos al vaciar buffers a disco.

## 4. Pensamiento arquitectónico y trade-offs

- **`%w` (envolver) vs `%v` (formatear opaco):** usa `%w` cuando la causa forme parte del contrato que tu llamador tiene derecho a inspeccionar; usa `%v` cuando quieras **ocultar detalles de implementación** (p. ej., no acoplar consumidores públicos a errores específicos de un driver interno).
- **Maneja un error una sola vez (*Handle an error once*):** o lo registras y resuelves en tu capa, o lo envuelves con contexto y lo devuelves hacia arriba; hacer `log.Printf(err)` **y además** `return err` en cada capa multiplica líneas duplicadas de ruido en los logs.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: comparar errores con `==` o type assertion directa `err.(*ValidationError)`
// (ambos fallan en cuanto cualquier capa intermedia añade contexto con fmt.Errorf("%w", err)).
if err == ErrInvalidAge {} // Falso si fue envuelto!

// INCORRECTO 2: `defer wc.Close()` descartando el error de cierre tras escribir datos.

// CORRECTO: inspeccionar siempre el árbol de errores con errors.Is / errors.As y unir Close().
var valErr *ValidationError
if errors.As(err, &valErr) {
    // Acceso seguro a valErr.Field incluso a través de múltiples niveles de wrapping.
}
```

### Errores frecuentes
- Devolver `var err *ValidationError` (`nil` tipado) como `error`: recuerda devolver `nil` explícito si no hubo fallo.
- Registrar y reenviar el mismo error en tres capas consecutivas (*double error handling*).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar centinelas + `errors.Is`:** cuando el llamador necesita ramificar flujo por condición fija (ej. `errNotFound` -> `404`).
- **Usar structs + `errors.As`:** cuando el llamador necesita datos dinámicos del fallo (campo inválido, código de reintento, offset corrupto).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/typed-errors
go test -v -cover ./03-types-functions-errors/typed-errors
```

Salida esperada:

```text
profile=Ada adult=true
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md).
- **Siguiente paso:** [Funciones, closures y `defer`](../functions-closures-defer/README.md) y [Generics](../generics/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 09 (*Sentinel errors, Custom errors, Error wrapping, Multiple error wrapping, `errors.Is`, `errors.As`, Error handling with `defer`*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 06 (*#49 Wrapping errors, #50 Checking an error type inaccurately, #51 Checking an error value inaccurately, #52 Handling an error twice, #54 Not handling defer errors*).
