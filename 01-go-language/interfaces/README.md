# Interfaces (`interfaces`)

## 1. Definición y por qué existe

Una interfaz en Go define un contrato de comportamiento mediante un conjunto de firmas de métodos. A diferencia del tipado nominal tradicional (`implements`), Go utiliza **tipado estructural implícito**: cualquier tipo concreto que posea los métodos requeridos satisface la interfaz automáticamente, sin acoplarse al paquete que la declara.

## 2. Modelo mental y cómo funciona

- En [main.go](main.go), `Measurable` declara un único método `Area() int`.
- `Rectangle` define `func (rectangle Rectangle) Area() int` sobre un receptor por valor.
- `areaOf(shape Measurable)` depende únicamente de la capacidad de calcular un área, no de los campos internos (`Width`, `Height`) de `Rectangle`. En tiempo de ejecución, un valor de interfaz almacena internamente un par `(tipo concreto, valor/puntero)`.

## 3. Casos de uso

- Inyección de dependencias en servicios HTTP y de dominio (por ejemplo, `noteStore` en [notes-api](../../11-web-development/notes-api/README.md) o `emailSender` en [background-email-worker](../../projects/background-email-worker/README.md)).
- Composición con contratos universales de la biblioteca estándar como `io.Reader`, `io.Writer` y `http.Handler`.

## 4. Pensamiento arquitectónico y trade-offs

- **Descubrir interfaces en el consumidor, no inventarlas en el productor:** la interfaz debe vivir en el paquete que *necesita* la operación. Si un repositorio concreto exporta una interfaz de 20 métodos antes de tener un segundo consumidor, acopla a todos sus clientes (*interface pollution*).
- **Acepta interfaces, retorna structs:** retornar tipos concretos evita indirecciones innecesarias y permite añadir métodos nuevos sin romper implementaciones existentes; aceptar interfaces pequeñas facilita sustituir infraestructura por fakes en tests.
- **Coste:** despachar llamadas a través de una interfaz implica indirección dinámica y puede provocar que valores escapen al heap.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: "Interface pollution" en el productor con métodos que el consumidor no usa.
type ShapeService interface {
    Area() int
    Perimeter() int
    DrawSVG() []byte
    PersistToDB() error
}

// CORRECTO: interfaz mínima definida junto a la función consumidora.
type Measurable interface {
    Area() int
}

func areaOf(shape Measurable) int {
    return shape.Area()
}
```

### Errores frecuentes
- Crear interfaces especulativas con una sola implementación cuando tampoco aportan aislamiento de E/S en tests.
- Devolver un puntero concreto `nil` envuelto en una interfaz: la interfaz resultante **no es `== nil`** porque ya contiene información de tipo dinámico.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** cuando existen múltiples implementaciones reales o cuando necesitas aislar un límite externo (red, base de datos, reloj, correo) con un fake en pruebas.
- **Evitarlo:** para estructuras de datos puras o funciones internas donde un struct concreto es más claro y rápido.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/interfaces
go test -v ./01-go-language/interfaces
```

Salida esperada:

```text
area: 12
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Control de flujo](../control-flow/README.md).
- **Siguiente paso:** [Tipos definidos y errores](../../03-types-functions-errors/typed-errors/README.md) y [API REST de notas con FakeDB](../../11-web-development/notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 07 (*Types, Methods & Interfaces*: implicit interfaces, accept interfaces return structs).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*Interface pollution*, *Producer-side interfaces*, *Returning interfaces*).
  - **Libro 07 — *Cloud Native Go***: Cap. 2 y 3 (*Composition and structural typing*).
