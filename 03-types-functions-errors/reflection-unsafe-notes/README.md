# Avanzado: Reflexión, `unsafe` (alineación) y notas sobre `cgo` (`reflection-unsafe-notes`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

> **Advertencia pedagógica:** `reflect`, `unsafe` y `cgo` son mecanismos de último recurso. Sacrifican verificaciones en tiempo de compilación, rendimiento o garantías de seguridad de memoria/portabilidad de Go. En aplicaciones de negocio casi siempre deben preferirse tipos concretos, interfaces, código generado o [Generics](../generics/README.md).

## 1. Definición y por qué existen

- **`reflect`:** permite inspeccionar y manipular tipos, *kinds*, campos y *struct tags* dinámicamente en tiempo de ejecución cuando la forma concreta del dato no se conoce al compilar (como hace internamente `encoding/json`).
- **`unsafe`:** permite consultar tamaños y desplazamientos exactos de memoria (`Sizeof`, `Alignof`, `Offsetof`) —y realizar conversiones de punteros que saltan el sistema de tipos— para interactuar con el sistema operativo o analizar *layout* de memoria.
- **`cgo`:** puente FFI (*Foreign Function Interface*) para enlazar bibliotecas escritas en C desde Go *(documentado aquí conceptualmente sin activar `import "C"` para preservar la compilación pura `CGO_ENABLED=0` del repositorio)*.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Alineación y *padding* de structs (`PaddedRecord` vs `CompactRecord`):**
   - La CPU lee memoria en múltiplos del ancho de palabra (8 bytes en sistemas de 64 bits). Un campo `int64` debe comenzar en una dirección múltiplo de 8.
   - En `PaddedRecord{bool, int64, bool}`, el compilador inserta **7 bytes vacíos** después de cada `bool`, ocupando **24 bytes**.
   - Reordenando de mayor a menor tamaño en `CompactRecord{int64, bool, bool}`, ambos `bool` comparten la segunda palabra de 8 bytes, reduciendo el tamaño a **16 bytes** (-33 % de RAM por millón de instancias) sin cambiar una sola línea de lógica ni usar `unsafe.Pointer`.
2. **Inspección defensiva con `reflect` (`validateRequiredTags`):**
   - Muchos métodos de `reflect.Value` (como `.Elem()`, `.NumField()` o `.String()`) **lanzan `panic`** si se invocan sobre el `Kind` equivocado. Por eso toda función con `reflect` debe comprobar `rv.Kind()` y `rv.IsNil()` explícitamente antes de acceder a los campos.

## 3. Por qué `cgo` se mantiene aislado del camino principal

Según **Libro 01 (Cap. 16)** y **Libro 07 (Cap. 2)**:
- **Fricción de llamadas y planificador:** cruzar la frontera Go <-> C cuesta órdenes de magnitud más que una llamada Go normal y bloquea hilos del sistema operativo fuera del control ligero de las goroutines, además de que la pila de C no es redimensionable por el runtime de Go.
- **Pérdida de portabilidad y contenedores mínimos:** habilitar `cgo` exige tener `gcc`/`clang` y cabeceras C para cada plataforma destino, complica la compilación cruzada (`GOOS`/`GOARCH`) e impide desplegar binarios estáticos directos sobre `FROM scratch` salvo enlazado estático C cuidadoso.
- **Seguridad de memoria:** un desbordamiento de buffer en C corrompe todo el proceso Go sin protección del Garbage Collector.

## Casos de uso

- **Inspección defensiva de *struct tags* (`reflect`):** cargadores genéricos de configuración desde variables de entorno, sanitizadores/redactores de campos sensibles en logs (`log:"redact"`) y codecs en bordes de infraestructura que verifican `Kind()` e `IsNil()` antes de leer metadatos.
- **Compactación de memoria por alineación (`unsafe.Sizeof` / `Offsetof`):** auditoría y reordenación de campos (de mayor a menor ancho) en nodos de índices en memoria, tablas de ruteo o cachés con millones de entradas en RAM, ahorrando un 25–35 % de heap sin recurrir a `unsafe.Pointer`.
- **Aislamiento de fronteras FFI (`cgo` detrás de interfaces y *build tags*):** integración puntual con módulos criptográficos HSM (PKCS#11), drivers C heredados o motores nativos sin contaminar el resto de microservicios compilados con `CGO_ENABLED=0` para imágenes `FROM scratch`.

## 4. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: llamar reflect.ValueOf(x).NumField() sin comprobar Kind() -> panic si pasan un puntero o int!
// INCORRECTO 2: usar unsafe.Pointer para convertir structs incompatibles o acceder a campos privados de terceros,
// rompiendo las garantías de compatibilidad entre versiones de Go (Go 1 Compatibility Promise NO cubre unsafe).

// CORRECTO: usar validadores tipados en el dominio (como en notes-api); si escribes un borde genérico con reflect,
// verifica siempre Kind() e IsNil(), y limita `unsafe` a consultas seguras de diagnóstico (`Sizeof` / `Offsetof`).
```

### Errores frecuentes
- Usar `reflect` para escribir funciones polimórficas sobre slices o números que hoy se resuelven estáticamente y 10× más rápido con [Generics](../generics/README.md).
- Reordenar obsesivamente campos de cada struct de configuración que solo se instancia una vez al arrancar (la optimización de alineación solo importa en structs instanciados cientos de miles o millones de veces en slices/cachés).

## 5. Cuándo usarlo / Cuándo evitarlo

- **`reflect`:** solo en serializadores, codecs o lectura de *struct tags* en bordes de infraestructura; evítalo en lógica de negocio.
- **`unsafe.Sizeof` / alineación:** para auditar consumo de memoria de nodos de árboles, índices o cachés masivas en RAM.
- **`unsafe.Pointer` y `cgo`:** evítalos salvo que no exista implementación en Go puro para una syscall o biblioteca nativa imprescindible, y aíslalos detrás de una interfaz Go con build tags.

## 6. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./03-types-functions-errors/reflection-unsafe-notes
go test -v -cover ./03-types-functions-errors/reflection-unsafe-notes
```

Salida esperada (en arquitectura de 64 bits):

```text
padded=24B compact=16B missing=[Target]
```

## 7. Relacionado y referencias bibliográficas

- **Comparar con:** [Generics](../generics/README.md) y [Experimentos de rendimiento](../../06-performance/experiments/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 01 — *Learning Go***: Cap. 16 (*Advanced Go: Reflection, `unsafe` & `cgo` — reflection limitations, memory size and offsets, `cgo` trade-offs*).
  - **Libro 06 — *100 Go Mistakes***: Cap. 11 (*#94 Not being aware of data alignment*).
