# Interfaces, composición y trampa de `nil` (`interfaces`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Una interfaz en Go describe un conjunto de métodos satisfechos mediante **tipado estructural implícito**. Además de desacoplar paquetes consumidores de implementaciones concretas, Go permite componer interfaces pequeñas en contratos mayores (`NamedShape`) e inspeccionar capacidades opcionales en tiempo de ejecución mediante aserciones seguras (`value, ok := x.(T)`).

## 2. Modelo mental y cómo funciona

Internamente, todo valor de interfaz consta de **dos palabras en tiempo de ejecución**: `(tab/tipo concreto, puntero al dato)`.
- **Una interfaz solo es `== nil` cuando AMBOS campos (`tipo` y `dato`) son `nil`.**
- En [main.go](main.go), `makeShapeTypedNilBad(false)` retorna `var rect *Rectangle = nil` convertido a `Measurable`. La interfaz resultante contiene `(tipo = *Rectangle, dato = nil)`, por lo que **`bad == nil` evalúa a `false`**, y si el llamador confía en `if shape != nil { shape.Area() }` provocará un `panic` al desreferenciar el puntero nulo.
- `makeShape(false)` retorna explícitamente `nil` sin tipo concreto adjunto (`(nil, nil)`), que sí satisface `good == nil`.
- `describe(shape)` usa la forma segura de dos valores `named, ok := shape.(Named)` para consultar capacidades adicionales sin arriesgar un `panic`.

## 3. Casos de uso

- **Puertos mínimos definidos por el consumidor:** handlers HTTP o casos de uso que declaran una interfaz local de 1-2 métodos (`noteStore`, `paymentAuthorizer`) para alternar entre Postgres/pasarelas reales en producción y fakes deterministas en memoria durante `go test`.
- **Composición de contratos granulares:** ensamblaje de capacidades atómicas (`io.Reader` + `io.Closer` -> `io.ReadCloser`, o `Measurable` + `Named` -> `NamedShape`) para que cada función exija únicamente los métodos que invoca.
- **Detección segura de capacidades opcionales (`comma-ok`):** middlewares HTTP y loggers que consultan `flusher, ok := w.(http.Flusher)` o `writerTo, ok := r.(io.WriterTo)` para activar *streaming* SSE o copia *zero-copy* sin provocar `panic` cuando el adaptador no lo soporta.
- **Prevención de la trampa de `nil` tipado:** validadores y adaptadores de dominio que devuelven `return nil` literal en vez de un puntero concreto `*ValidationError` nulo, evitando que el middleware de errores interprete respuestas exitosas como fallos `err != nil`.

## 4. Pensamiento arquitectónico y trade-offs

- **Composición sobre interfaces monolíticas:** construir contratos a partir de piezas de 1 método (`Measurable` + `Named` -> `NamedShape`) permite que cada función pida exactamente el subconjunto mínimo que utiliza.
- **Nunca devuelvas un puntero concreto de error o entidad potencialmente `nil` asignado a una variable tipada que se convierte implícitamente en interfaz (`error` o interfaz de dominio):** devuelve `return nil` explícitamente.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: devolver un puntero tipado nil envuelto en una interfaz (p. ej. `error` o `Measurable`).
func makeShapeTypedNilBad(valid bool) Measurable {
    var rect *Rectangle
    if valid {
        rect = &Rectangle{Width: 2, Height: 2}
    }
    return rect // Si !valid, retorna (*Rectangle, nil) != nil -> trampa mortal para el llamador.
}

// INCORRECTO 2: aserción de tipo de 1 solo valor `n := shape.(Named)` -> hace panic si no cumple Named.

// CORRECTO: retornar `nil` literal y usar siempre aserción `named, ok := shape.(Named)`.
```

### Errores frecuentes
- Definir interfaces enormes en el paquete proveedor antes de que exista un consumidor real (*interface pollution*).
- Devolver `var customErr *MyError` al final de una función que retorna `error`: si no ocurrió ningún fallo, el llamador verá `err != nil` verdadero.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en fronteras de subsistemas, E/S y puntos de extensión con más de una implementación (real + fake).
- **Evitarlo:** no abuses de `any` (`interface{}`) perdiendo seguridad estática cuando un tipo concreto o una función genérica con constraints ([Generics](../../03-types-functions-errors/generics/README.md)) exprese mejor el contrato.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/interfaces
go test -v -cover ./01-go-language/interfaces
```

Salida esperada:

```text
area: 12
describe: rectangle=12
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Control de flujo](../control-flow/README.md).
- **Siguiente paso:** [Punteros, structs y embedding](../../02-data-structures-memory/pointers-structs-embedding/README.md) y [Generics](../../03-types-functions-errors/generics/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 07 (*Implicit interfaces, Interface composition, Interfaces and nil, Type assertions*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*#5 Interface pollution, #6 Interface on the producer side, #7 Returning interfaces*) y Cap. 06 (*Returning a typed nil error*).
