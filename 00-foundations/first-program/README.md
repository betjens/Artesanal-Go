# Primer programa Go (`first-program`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Todo binario ejecutable en Go comienza en un paquete declarado como `package main` con una función `func main()` sin argumentos ni valores de retorno. Este punto de entrada único elimina ambigüedades sobre dónde arranca un proceso y permite que la herramienta `go build` / `go run` produzca un binario nativo autocontenido dentro de un módulo (`go.mod`).

## 2. Modelo mental y cómo funciona

- **`package main` vs paquetes de biblioteca:** cualquier nombre de paquete distinto de `main` compila como biblioteca reutilizable; solo `package main` genera un ejecutable.
- **Separación de arranque y lógica:** en [main.go](main.go), la función `greeting()` encapsula la regla verificable y `main()` se limita a escribir en salida estándar (`fmt.Println`), permitiendo probar la lógica con `go test` sin lanzar subprocesos.
- **Finalización del proceso:** cuando `main()` retorna, el proceso termina inmediatamente (sin esperar a otras goroutines que no hayan sido sincronizadas).

## 3. Casos de uso

- **Puntos de entrada multi-binario (`package main`):** organización `cmd/api/main.go`, `cmd/worker/main.go` y `cmd/migrator/main.go` en un mismo módulo Go que comparte paquetes de dominio bajo `internal/`.
- **Separación entre arranque e invocación verificable:** delegación de `main()` hacia funciones puras o un `run(ctx, stdout, env) error` para probar el ciclo de arranque en memoria con `go test` sin lanzar subprocesos.
- **Cierre limpio del proceso sin `os.Exit` prematuro:** retorno ordenado desde `main()` tras drenar conexiones HTTP o buffers de logs para garantizar que todas las funciones `defer` registradas se ejecuten antes de terminar el proceso.

## 4. Pensamiento arquitectónico y trade-offs

`main` es la **raíz de composición (*Composition Root*)**: conoce a las implementaciones concretas (flags, entorno, puertos, repositorios), pero ningún paquete del sistema depende de `main`. Mantener `main` delgado evita acoplar reglas del dominio a `os.Stdout`, `os.Exit` o variables de entorno.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: acoplar la regla directamente a main() y os.Exit impide probarla en memoria.
func main() {
    fmt.Println("Hola, Go")
    os.Exit(0) // Además, os.Exit impide que se ejecuten funciones defer registradas.
}

// CORRECTO: extraer funciones puras o un run() error comprobable desde tests.
func greeting() string { return "Hola, Go" }
func main()            { fmt.Println(greeting()) }
```

### Errores frecuentes
- Nombrar el archivo `main.go` pero declarar `package app`: `go run` rechazará ejecutarlo porque el nombre del paquete, no el del archivo, define si es ejecutable.
- Llamar `os.Exit` o `log.Fatal` en código de negocio en lugar de devolver un `error` hasta `main`.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** para cada binario desplegable o ejemplo ejecutable autónomo.
- **Evitarlo:** para código compartido entre servicios; ese código pertenece a paquetes importables (o `internal/` si no debe exponerse fuera del módulo).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./00-foundations/first-program
go test -v ./00-foundations/first-program
```

Salida esperada de `go run`:

```text
Hola, Go
```

## 8. Relacionado y referencias bibliográficas

- **Siguiente paso:** [Control de flujo](../../01-go-language/control-flow/README.md) y [Flujo de pruebas y calidad](../../05-testing-quality/quality-workflow/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 01 (*Go Environment & Tooling*) y Cap. 10 (*Modules, Packages & Dependencies*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 01 (*Project organization*).
