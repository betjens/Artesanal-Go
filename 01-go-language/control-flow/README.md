# Control de flujo (`control-flow`)

## 1. Definición y por qué existe

Go reduce deliberadamente las estructuras de control a un conjunto mínimo y ortogonal (`if`, `for` y `switch`) para que la lectura de cualquier función sea lineal y predecible. No existen bucles `while` o `do-while` separados ni operador ternario `?:`.

## 2. Modelo mental y cómo funciona

- **`for` como único bucle:** en [main.go](main.go), `sumTo` usa la forma clásica de tres cláusulas (`for value := 1; value <= limit; value++`) con alcance léxico restringido al bloque del bucle.
- **`switch` sin expresión y sin *fallthrough* implícito:** `classify(score)` evalúa condiciones booleanas de arriba abajo y retorna en la primera rama verdadera. A diferencia de C o Java, Go **no cae al siguiente `case`** salvo que se escriba `fallthrough` explícitamente, eliminando toda una categoría de errores por `break` olvidados.

## 3. Casos de uso

- Clasificación de reglas de dominio, validación de rangos y máquinas de estados simples con condiciones mutuamente excluyentes.
- Acumulaciones e iteraciones deterministas sobre colecciones o intervalos numéricos.

## 4. Pensamiento arquitectónico y trade-offs

El flujo de control pertenece a funciones pequeñas, puras y enfocadas. Alinear el camino feliz a la izquierda mediante retornos tempranos (*early returns*) o `switch` sin expresión reduce la complejidad ciclomática y permite verificar todos los bordes con pruebas de tabla sin levantar infraestructura.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: anidamiento profundo ("arrow code") difícil de leer y propenso a omitir bordes.
func classifyBad(score int) string {
    if score >= 0 {
        if score < 100 {
            if score >= 60 {
                return "pass"
            } else {
                return "fail"
            }
        }
    }
    return "invalid"
}

// CORRECTO: switch sin expresión con casos ordenados y límites explícitos.
func classify(score int) string {
    switch {
    case score < 0:
        return "invalid"
    case score < 60:
        return "fail"
    case score < 100:
        return "pass"
    default:
        return "invalid"
    }
}
```

### Errores frecuentes
- Omitir valores frontera (`0`, `59`, `60`, `99`, `100`) en condiciones `<` vs `<=`.
- Redefinir variables con `:=` dentro de un bloque `if` o `for` ocultando (*variable shadowing*) la variable externa.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `switch` sin expresión:** cuando se evalúan 3 o más condiciones escalonadas sobre una o varias variables.
- **Usar `if` con retorno temprano:** para guardas de error (`if err != nil { return err }`) y precondiciones simples.
- **Evitar:** mezclar reglas de clasificación con operaciones de E/S en la misma función.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/control-flow
go test -v ./01-go-language/control-flow
```

Salida esperada:

```text
sum: 15
result: pass
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Primer programa Go](../../00-foundations/first-program/README.md).
- **Siguiente paso:** [Interfaces](../interfaces/README.md) y [Arrays, slices y maps](../../02-data-structures-memory/collections/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 04 (*Control Flow & Scope*: bloques, `for`, expressionless `switch`).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*Unnecessary nested code*, *Variable shadowing*) y Cap. 03 (*Control Structures*).
  - **Libro 07 — *Cloud Native Go***: Cap. 3 (*Control structures*).
