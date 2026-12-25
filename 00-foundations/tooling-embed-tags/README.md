# Tooling, `embed.FS` y Build Tags (`tooling-embed-tags`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Distribuir una aplicación Go junto con carpetas sueltas de plantillas, migraciones SQL o activos estáticos introduce fallos operativos cuando el binario se ejecuta desde otro directorio de trabajo. Go resuelve esto en el propio compilador mediante:
- **`//go:embed` (`embed.FS`):** empaqueta archivos estáticos dentro del binario en tiempo de compilación y los expone bajo la interfaz estándar `io/fs.FS`.
- **Build tags (`//go:build`):** seleccionan qué archivos `.go` participan en la compilación según sistema operativo, arquitectura o etiquetas personalizadas (`-tags=minimal`).
- **`runtime/debug.ReadBuildInfo`:** permite inspeccionar en tiempo de ejecución la versión de Go, el módulo y los ajustes con los que se construyó el binario.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), [edition_standard.go](edition_standard.go) y [edition_minimal.go](edition_minimal.go):
1. `//go:embed assets/banner.txt` rellena `embeddedAssets` durante `go build` (solo lectura, en memoria del ejecutable).
2. `loadBanner(filesystem fs.FS)` recibe la abstracción `fs.FS` en lugar de `embed.FS` concreto, lo que permite inyectar `testing/fstest.MapFS` en [main_test.go](main_test.go) para simular archivos ausentes o variaciones sin tocar disco.
3. `//go:build !minimal` y `//go:build minimal` son mutuamente excluyentes: exactamente una implementación de `editionName()` se compila en cada binario.

## 3. Casos de uso

- **Activos embebidos desacoplados con `io/fs.FS` (`//go:embed`):** empaquetar migraciones `.sql`, plantillas `html/template` o especificaciones OpenAPI dentro de un binario `FROM scratch`, inyectando `testing/fstest.MapFS` en tests unitarios para simular archivos corruptos o ausentes sin tocar disco.
- **Selección condicional en compilación (`//go:build`):** separar implementaciones dependientes del kernel (syscalls Linux vs Windows), variantes de binario (`-tags=minimal` para entornos embebidos/CLI ligeros) o suites `-tags=integration` que requieren infraestructura real.
- **Auditoría del binario en producción (`debug.ReadBuildInfo`):** reportar versión exacta del compilador Go, flags de compilación y revisión VCS en endpoints de diagnóstico (`/healthz`, `/version`) y trazas de observabilidad al iniciar un pod.

## 4. Pensamiento arquitectónico y trade-offs

- **`embed.FS` aumenta el tamaño del binario y es inmutable:** ideal para plantillas, certificados públicos de CA internas o esquemas SQL pequeños; inadecuado para archivos multimedia de cientos de megabytes o configuraciones secretas (¡nunca incrustes `.env` ni claves privadas con `//go:embed`!).
- **Moderación con Build Tags:** abusar de etiquetas condicionales multiplica combinaciones que dejan de compilarse en el flujo normal. Mantén la superficie de archivos con `//go:build` mínima y verifica las etiquetas relevantes en CI.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: abrir rutas relativas al directorio actual o dejar espacio en `// go:embed`.
// (Un espacio entre `//` y `go:embed` convierte la directiva en un comentario ignorado en silencio; `go vet` avisa).
raw, err := os.ReadFile("assets/banner.txt") // Falla si el binario se invoca desde otra carpeta.

// INCORRECTO 2: acoplar la firma a `embed.FS` concreto en vez de `fs.FS`.
func loadBad(e embed.FS) (string, error) // Impide probar casos de error con fstest.MapFS.

// CORRECTO: directiva `//go:embed` sin espacio y consumidor que acepta `fs.FS`.
func loadBanner(filesystem fs.FS) (string, error)
```

### Errores frecuentes
- Olvidar la línea en blanco obligatoria después de `//go:build ...` (sin línea vacía antes de `package`, la directiva se interpreta como doc comment del paquete).
- Intentar incrustar rutas con `..` fuera del directorio del paquete Go (prohibido por seguridad por el compilador).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar `embed.FS`:** para activos estáticos versionados junto al código cuyo ciclo de vida coincide con el del binario.
- **Usar `//go:build`:** para aislamiento de sistema operativo o suites opcionales de integración externa.
- **Evitar:** usar build tags para feature flags de negocio que deban activarse/desactivarse en caliente por entorno (ver [14 — Servicio observable](../../14-observability/observable-api/README.md)).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./00-foundations/tooling-embed-tags
go run -tags minimal ./00-foundations/tooling-embed-tags
go test -v -cover ./00-foundations/tooling-embed-tags
go test -tags minimal ./00-foundations/tooling-embed-tags
```

Salida representativa:

```text
banner: Artesanal Go — recurso embebido en tiempo de compilacion | edition: standard | toolchain: go1.27.5
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Primer programa Go](../first-program/README.md).
- **Siguiente paso:** [15 — Configuración y despliegue](../../15-configuration-deployment/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 01 (*Build tags, Embedding files with `embed`*), Cap. 11 (*Build information*) y Cap. 15 (*Build tags in tests*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 10 (*Test categorization & Build tags*).
  - **Libro 08 — *Let's Go***: Cap. 12 (*Embedded files*).
