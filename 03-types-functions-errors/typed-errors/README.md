# Tipos definidos y errores centinela (`typed-errors`)

## 1. Definición y por qué existe

Go permite crear **tipos definidos** (`type Age int`) con identidad propia y métodos asociados, y modela los fallos esperables como **valores explícitos del tipo interfaz `error`** en lugar de excepciones ocultas. Combinar ambos mecanismos permite proteger invariantes del dominio en el momento de construcción y obligar al llamador a tratar los casos inválidos en el flujo normal del código.

## 2. Modelo mental y cómo funciona

- **Distinción en tiempo de compilación:** aunque `Age` tiene representación subyacente `int`, Go impide mezclar un `int` arbitrario donde se espera un `Age` sin una conversión explícita.
- **Constructor validador (`NewAge`):** en [main.go](main.go), `NewAge(value int) (Age, error)` verifica que la edad esté en `[0, 130]`. Si falla, retorna el valor cero y el error centinela `ErrInvalidAge`.
- **Error centinela:** `var ErrInvalidAge = errors.New(...)` representa una condición específica que los consumidores pueden comprobar con `errors.Is(err, ErrInvalidAge)` sin acoplarse al texto del mensaje.

## 3. Casos de uso

- Tipos de dominio con restricciones estrictas (edades, montos positivos, identificadores, códigos ISO, correos normalizados).
- Contratos de repositorios y servicios (`errNotFound`, `errUserExists`, `errInsufficientFunds`) que las capas superiores traducen a respuestas HTTP `400`, `404` o `409`.

## 4. Pensamiento arquitectónico y trade-offs

- **Evitar *Primitive Obsession*:** cuando un concepto pasa como `int` o `string` crudo por cinco capas, cada función repite validaciones defensivas o asume erróneamente que alguien ya validó. Un tipo definido centraliza la regla en un único lugar.
- **Límite de los errores centinela:** forman parte de la API pública del paquete. Úsalos solo cuando el llamador realmente deba tomar una decisión programática distinta ante ese error; si solo necesita registrar contexto adicional, basta con envolver el error.
- **Limitación del valor cero en Go:** un llamador dentro o fuera del paquete aún puede declarar `var a Age = -5` con conversión directa si el tipo es exportado; cuando la invariante sea crítica entre paquetes, puede encapsularse en un `struct` con campos no exportados.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: lanzar panic ante entradas de usuario inválidas o comparar strings de error.
func MustAgeBad(v int) int {
    if v < 0 || v > 130 {
        panic("invalid age") // Derrumba el proceso ante un dato externo esperable.
    }
    return v
}

// CORRECTO: devolver (Age, error) y comprobar con errors.Is.
age, err := NewAge(input)
if errors.Is(err, ErrInvalidAge) {
    // Manejar entrada inválida de forma controlada (ej. HTTP 400).
}
```

### Errores frecuentes
- Ignorar el `error` con `_` y operar sobre el valor cero devuelto.
- Comparar `err.Error() == "age must be..."` en lugar de usar `errors.Is`, rompiendo el código ante cualquier mejora de redacción del mensaje.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** para conceptos del dominio con reglas de negocio propias y fallos esperables en fronteras de entrada o almacenamiento.
- **Evitarlo:** no reserves `error` para defectos imposibles del programador ni uses `panic` para validación de datos de usuario.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/typed-errors
go test -v ./03-types-functions-errors/typed-errors
```

Salida esperada:

```text
adult: true
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Interfaces](../../01-go-language/interfaces/README.md) y [Arrays, slices y maps](../../02-data-structures-memory/collections/README.md).
- **Siguiente paso:** [Simulación de transacciones](../../08-data-systems/transaction-simulation/README.md) y [API REST de notas](../../11-web-development/notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 07 (*Custom types, Methods*) y Cap. 09 (*Error Handling*: errors as values, sentinel errors, `errors.Is`).
  - **Libro 06 — *100 Go Mistakes***: Cap. 06 (*Panic misuse*, *Error value checking*, *Ignored errors*).
