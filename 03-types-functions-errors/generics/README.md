# Generics, restricciones y conjuntos de tipos (`generics`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Antes de Go 1.18, reutilizar una estructura de datos (como un conjunto, pila o caché) o un algoritmo sobre colecciones (`Filter`, `Min`, `Sum`) obligaba a elegir entre tres malas opciones: duplicar la función por cada tipo concreto, usar `any` perdiendo verificación en compilación (con *boxing* y type assertions), o recurrir a `reflect` lento. Los **parámetros de tipo (*Generics*)** permiten parametrizar funciones y tipos verificados estáticamente mediante **interfaces de restricción (*type constraints*)**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Type sets y aproximación `~T` (`Number` y `SumNumbers`):**
   - Una interfaz de restricción `type Number interface { ~int | ~int64 | ~float64 }` define un **conjunto de tipos (*type set*)** que admiten el operador `+`.
   - El prefijo `~` incluye a todos los tipos definidos cuya representación subyacente sea ese tipo primitivo, permitiendo pasar `[]Cents` (`type Cents int64`) a `SumNumbers(prices)` con **inferencia automática de tipos** (sin escribir `SumNumbers[Cents](prices)`).
2. **Restricciones predeclaradas `any` y `comparable`:**
   - `Filter[T any]` funciona para cualquier tipo porque no compara ni opera directamente sobre `T`, sino que delega en `predicate func(T) bool`.
   - `Set[T comparable]` exige `comparable` porque las claves de un `map[T]struct{}` en Go deben soportar `==` y `!=`.

## 3. Casos de uso

- **Agregaciones numéricas con aproximación `~T` (`~int64 | ~float64`):** motores de facturación, cuotas y métricas que suman o comparan directamente tipos definidos del dominio (`Cents`, `BasisPoints`, `Milliseconds`) sin conversiones repetitivas ni duplicar funciones por tipo primitivo.
- **Contenedores tipados con `comparable` (`Set[T]`, `Cache[K, V]`):** deduplicación en memoria de `OrderID`, claves de inquilino o permisos RBAC con verificación estática en compilación, evitando *boxing* a `any` y aserciones de tipo propensas a `panic`.
- **Transformaciones de colecciones y paginación (`Filter[T any]`):** filtrado, particionado en lotes (*chunking*) y proyección de slices tipados de DTOs o eventos entre capas de aplicación conservando intacto el tipo concreto de salida.

## 4. Pensamiento arquitectónico y trade-offs

- **Interfaces de comportamiento vs Generics:**
  - Si necesitas llamar a un **método** sobre un argumento (p. ej. `Read([]byte)` en `io.Reader`), **usa una interfaz ordinaria, NO un parámetro de tipo genérico** (`func readAll(r io.Reader)` es más simple, clara y no genera código extra frente a `func readAll[R io.Reader](r R)`).
  - Usa Generics para **estructuras de datos contenedoras**, funciones que operan con operadores del lenguaje (`+`, `<`, `==`) sobre tipos primitivos/definidos, o funciones cuya firma conecta el tipo de entrada con el tipo exacto de salida (`Filter([]T) []T`).
- **Rendimiento (*Efficient Go Cap. 02*):** Go implementa generics mediante *GCShape stenciling* con diccionarios: evita el coste de `reflect`, aunque cuando se parametriza con interfaces o punteros puede mantener indirección dinámica, por lo que si el rendimiento es crítico siempre debe medirse con benchmarks.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: parametrizar con generics cuando una interfaz común ya basta ("generic pollution").
func ReadHeaderBad[R io.Reader](r R) ([]byte, error) // Complejidad innecesaria sobre `r io.Reader`.

// INCORRECTO 2: olvidar `~` en restricciones numéricas (`int | int64`), rechazando tipos de dominio como `Cents` o `Age`.

// CORRECTO: interfaz normal para polimorfismo de métodos; `~` en type sets para familias de tipos de valor.
type Number interface {
    ~int | ~int64 | ~float64
}
```

### Errores frecuentes
- Introducir parámetros de tipo antes de tener al menos dos o tres usos concretos reales (*abstracción prematura*).
- Intentar declarar parámetros de tipo nuevos en un método que no existen en el struct receptor (`func (s *Service) Run[T any]()` no está permitido en Go; la función debe ser de nivel de paquete `func Run[T any](s *Service)`).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en contenedores de datos en memoria, utilidades sobre slices/maps/channels y algoritmos numéricos compartidos entre tipos definidos.
- **Evitarlo:** para sustituir interfaces de dominio (`noteStore`, `emailSender`) o crear jerarquías abstractas estilo Java/C++.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/generics
go test -v -cover ./03-types-functions-errors/generics
```

Salida esperada:

```text
total=900 expensive=[250 500] unique-tags=2
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md) y [Tipos definidos y errores](../typed-errors/README.md).
- **Siguiente paso:** [Reflexión, `unsafe` y notas sobre `cgo`](../reflection-unsafe-notes/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 08 (*Generics: type parameters, constraints, type sets, `~` type terms, `comparable`, idiomatic generics*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*#9 Being confused about when to use generics*).
  - **Libro 04 — *Efficient Go***: Cap. 02 (*Generics and performance*).
