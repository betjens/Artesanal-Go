# Funciones, closures, Functional Options y `defer`/`recover` (`functions-closures-defer`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Las funciones en Go son **valores de primera clase**: pueden recibirse como parámetros, devolverse desde otras funciones, capturar variables de su entorno léxico (**closures**) y aceptar argumentos variádicos (`...T`). Combinadas con **`defer`** (limpieza determinista al salir de la función) y **`recover`** (confinamiento de `panic` en fronteras de subsistema), permiten construir APIs extensibles y gestión robusta de recursos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Patrón *Functional Options* (`NewClientConfig`, `WithTimeout`, `WithMaxRetries`):**
   - Go no tiene parámetros opcionales ni sobrecarga de constructores. Devolver closures `type Option func(*ClientConfig) error` permite ofrecer **valores por defecto seguros** (`NewClientConfig()`), extender opciones en el futuro sin romper llamadas existentes y **validar cada opción** al construir.
2. **Reglas exactas de `defer` (`traceStatusBad` vs `traceStatus`):**
   - Las llamadas registradas con `defer` se apilan en orden **LIFO** (último en entrar, primero en ejecutarse).
   - **Los argumentos pasados directamente a la función diferida se evalúan de inmediato en la línea del `defer`**, no cuando la función contenedora termina (`traceStatusBad` captura `"started"`). Envolver la llamada en un closure sin argumentos `defer func() { ... }()` lee la variable por referencia al finalizar (`"completed"`).
3. **Evitar `defer` directo dentro de bucles (`processBatchWithScopedDefer`):** un `defer` solo se ejecuta cuando retorna **la función**, no cuando termina la iteración `{}` del `for`. Si abres 10 000 archivos en un `for` con `defer f.Close()` directo, acumulas los 10 000 descriptores abiertos hasta el final. Extraer una función por ítem garantiza liberación inmediata en cada paso.
4. **Confinamiento de `panic` con `recover` (`runSafely`):** `recover()` solo funciona llamado directamente dentro de una función diferida (`defer func()`) y permite impedir que un `panic` accidental dentro de un handler o callback derrumbe todo el proceso servidor, traduciéndolo a un `error` en la frontera.

## 3. Casos de uso

- **Constructores evolutivos con *Functional Options* (`WithTimeout`, `WithMaxRetries`):** clientes HTTP/gRPC internos, pools de workers y servidores que ofrecen valores por defecto seguros, validan invariantes al arrancar y añaden nuevas opciones sin romper llamadas existentes.
- **Closures diferidos para telemetría y transacciones (`defer func() { ... }()`):** registro del estado final y latencia real de una operación al salir de la función, o ejecución condicional de `tx.Rollback()` leyendo el `err` final en lugar de capturar el valor inicial.
- **`defer` acotado por función auxiliar en bucles:** procesadores por lotes que abren miles de archivos S3/locales o cuerpos `http.Response.Body`, liberando cada descriptor al terminar cada ítem para evitar agotar el límite `ulimit` (`too many open files`).
- **Cortafuegos `recover()` en bordes de transporte y colas:** middlewares HTTP (`recoverPanic`) y consumidores de jobs en segundo plano que convierten un `panic` inesperado de un handler defectuoso en un error `500` controlado sin derribar el proceso completo.

## 4. Pensamiento arquitectónico y trade-offs

- **Functional Options vs Config Struct:** para tipos internos simples con 2 o 3 campos sin invariantes complejas, un `Config` struct plano es más simple y legible. Reserva *Functional Options* para APIs públicas reutilizables donde distinguir "valor no especificado" de "valor cero intencional" (como `WithMaxRetries(0)`) y mantener compatibilidad hacia atrás sea prioritario.
- **`panic`/`recover` NO es `try/catch`:** jamás uses `panic` como mecanismo de flujo normal entre tus paquetes; `recover` existe únicamente como cortafuegos defensivo en bordes de goroutine o transporte (como hace `net/http` por conexión).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: abrir recursos dentro de un bucle registrando `defer` en la función externa.
for _, path := range thousandFiles {
    f, _ := os.Open(path)
    defer f.Close() // ¡Ningún archivo se cierra hasta que termine toda la función!
}

// INCORRECTO 2: asumir que `defer log(status)` evaluará `status` al final de la función.

// CORRECTO: encapsular cada iteración en una función propia y usar closure `defer func() { ... }()`.
```

### Errores frecuentes
- Llamar `recover()` fuera de una función `defer` (siempre devuelve `nil` y no detiene el `panic`).
- Ignorar un `Option == nil` si un consumidor pasa condicionalmente una opción nula.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `defer`:** inmediatamente después de adquirir con éxito cualquier recurso (`Mutex.Lock`, `os.Open`, `sql.Tx`, `resp.Body`).
- **Evitar:** abusar de closures profundamente anidados cuando un pequeño struct con métodos haga explícito el estado capturado.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/functions-closures-defer
go test -v -cover ./03-types-functions-errors/functions-closures-defer
```

Salida esperada:

```text
timeout=2s retries=3 final-status=completed
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Tipos definidos y error wrapping](../typed-errors/README.md).
- **Siguiente paso:** [Generics](../generics/README.md) y [Reflexión y `unsafe`](../reflection-unsafe-notes/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 05 (*Variadic functions, Closures, Simulating optional parameters, `defer`*) y Cap. 09 (*Panic and Recover*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*#11 Not using the functional options pattern*), Cap. 03 (*#35 Using `defer` inside a loop*), Cap. 05 (*#47 Ignoring how `defer` arguments and receivers are evaluated*) y Cap. 06 (*#48 Panicking*).
