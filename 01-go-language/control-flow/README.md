# Control de flujo, alcance y `for-range` (`control-flow`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Go mantiene las estructuras de control en un conjunto reducido (`if`, `for`, `switch`) gobernado por **alcance léxico estricto por bloques `{}`**. Comprender cómo interactúan los bloques con la declaración corta `:=`, cómo `for-range` copia valores y cómo funcionan las etiquetas de bucle evita errores silenciosos muy frecuentes en código de producción.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **`for` y `switch` sin expresión (`sumTo`, `classify`):** `for` es la única construcción iterativa del lenguaje; `switch` evalúa casos de arriba abajo sin *fallthrough* automático.
2. **Bloques léxicos y *Variable Shadowing* (`resolvePortShadowed` vs `resolvePort`):** declarar `port := 9090` dentro de `if useCustom { ... }` crea una **nueva variable local al bloque `if`** que oculta a la externa; al cerrarse la llave `}`, la variable externa conserva `8080`.
3. **Copia de valores en `for-range` (`addBonusRangeCopy` vs `addBonus`):** en `for _, account := range accounts`, `account` es una **copia por valor** del elemento actual. Modificar `account.Balance` altera la copia temporal, no `accounts[i].Balance`.
4. **Etiquetas de bucle (`containsInMatrix`):** un `break` ordinario solo sale del `for` o `switch` más interno; `break search` permite salir limpiamente de bucles anidados (o de un `for` que envuelve un `select`).

*(Nota sobre Go 1.22+: a partir de Go 1.22 cada iteración de `for` crea su propia instancia de variable de iteración, eliminando el antiguo bug al capturar la variable del bucle en closures/goroutines; aun así, la copia por valor del elemento de `range` sigue aplicando igual).*

## 3. Casos de uso

- **Clasificación multi-umbral (`switch` sin expresión y *early return*):** evaluación legible de tramos de facturación, scoring antifraude o severidad de alertas SLO sin pirámides de `if / else if`.
- **Inicialización condicional sin *variable shadowing*:** configuración de puertos, conexiones TLS o clientes de base de datos según flags de entorno usando `var` previa y asignación `=`, evitando que `:=` dentro de un `if` deje la variable externa sin configurar.
- **Mutación *in-place* de lotes (`for i := range`):** aplicación de recargos, descuentos o normalización de campos sobre slices de miles de órdenes o cuentas en memoria sin perder los cambios en la copia temporal del elemento de `range`.
- **Salida controlada con etiquetas (`break label`):** interrupción inmediata de workers `for { select { ... } }` al cancelar un `context.Context`, o corte temprano al localizar una coincidencia en matrices/particiones anidadas.

## 4. Pensamiento arquitectónico y trade-offs

El control de flujo debe mantener una estructura plana (*happy path aligned left*). Declarar variables previas con `var` antes de un `if/else` en vez de usar `:=` dentro de las ramas elimina de raíz los bugs de *shadowing* (especialmente peligrosos con `client, err := ...` en bloques internos).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: variable shadowing con `:=` dentro de un if.
port := 8080
if useCustom {
    port := 9090 // Oculta `port` externo; fuera del `if` sigue valiendo 8080.
}

// INCORRECTO 2: intentar mutar un slice de structs a través de la copia de `range`.
for _, acc := range accounts {
    acc.Balance += 50 // Muta la copia local, el slice queda intacto.
}

// CORRECTO: asignar `=` sobre la variable externa y mutar indexando `accounts[i]`.
for i := range accounts {
    accounts[i].Balance += 50
}
```

### Errores frecuentes
- Usar `break` dentro de un `switch` o `select` que está dentro de un `for`, creyendo que romperá el `for` (solo rompe el `switch`/`select`; requiere etiqueta en el `for`).
- Evaluar en `for-range` que la expresión iterada se evalúa **una sola vez** al comenzar el bucle.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `for i := range slice`:** cuando necesites mutar los elementos del slice o evitar copiar structs pesados en cada paso.
- **Usar etiquetas `break`/`continue`:** solo en bucles anidados o `for-select` donde extraer una función auxiliar sea menos claro; evita `goto`.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./01-go-language/control-flow
go test -v -cover ./01-go-language/control-flow
```

Salida esperada:

```text
sum: 15
result: pass
port: 9090 balance: 125
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Primer programa Go](../../00-foundations/first-program/README.md).
- **Siguiente paso:** [Strings, runas y UTF-8](../strings-runes-utf8/README.md) e [Interfaces](../interfaces/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 04 (*Blocks, Variable shadowing, For-range loops, Loop labels, Expressionless switch*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*#1 Unintended variable shadowing, #2 Unnecessary nested code*) y Cap. 03 (*#30 Range loop value copying, #33 Break statement behavior*).
