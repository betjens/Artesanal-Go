# Sistemas OLTP vs OLAP Columnar y Percentiles de Latencia (`oltp-vs-olap-columnar`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Según **Libro 05 (*Designing Data-Intensive Applications*, Cap. 01, 02 y 04)**, intentar ejecutar consultas analíticas masivas sobre la misma estructura física que atiende transacciones de usuario en vivo degrada ambos mundos:
- **OLTP (*Online Transaction Processing*):** lee o modifica un puñado de registros completos identificados por clave primaria con requisitos estrictos de baja latencia ($p_{99}$ en milisegundos).
- **OLAP (*Online Analytical Processing*):** barre cientos de miles o millones de registros agregando solo **2 o 3 columnas** de una tabla que puede tener 100 columnas.
- **Métricas de respuesta (`p50`, `p95`, `p99` vs Media):** la media aritmética no corresponde a la experiencia de ningún usuario real y oculta colas largas (*tail latency outliers*).

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Orientación a filas (`OLTPStore`):** almacena cada `SaleRecord` completo junto y mantiene un índice `byID` para `GetByID` instantáneo. Si una consulta analítica suma `AmountCents` por `Region`, debe cargar en caché todas las demás columnas (`ID`, `ProductCode`, etc.).
2. **Orientación columnar con codificación de diccionario (`ColumnarOLAP`):**
   - Separa físicamente `regionCodes []uint16` y `amounts []int64` (aplicando la disposición *Struct of Arrays* medida en [06/memory-layout-alignment](../../06-performance/memory-layout-alignment/README.md)).
   - Comprime cadenas repetidas (`"EU"`, `"LATAM"`) mediante un diccionario entero `map[string]uint16`, de modo que el bucle interno compara enteros de 2 bytes contiguos en caché L1 en lugar de comparar strings.
3. **Percentiles *nearest-rank* (`SummarizeLatencies`):** en una muestra de 99 peticiones de `10ms` y 1 petición bloqueada de `1000ms`, la mediana ($p_{50} = 10\text{ms}$) describe al usuario típico, el extremo revela el problema de cola, mientras que la media (`~19.9ms`) inventa un número engañoso.

## 3. Casos de uso

- **Almacenamiento por filas para transacciones en vivo (`OLTPStore`):** APIs de pagos, carritos de compra y gestión de cuentas (*System of Record*) que leen o actualizan un registro completo localizado por `ID` primario en pocos milisegundos.
- **Almacenamiento columnar comprimido por diccionario (`ColumnarOLAP`):** motores analíticos, reportes financieros por región y almacenes de observabilidad (estilo ClickHouse, Parquet o DuckDB) que agregan millones de eventos barriendo únicamente 2 o 3 vectores enteros contiguos en caché de CPU.
- **Gobierno de SLOs mediante percentiles ($p_{50}, p_{95}, p_{99}$) frente a la media:** monitoreo de latencia en pasarelas API y bases de datos para detectar degradaciones de cola (*tail latency*) que afectan a los clientes con cuentas más grandes y que un promedio aritmético ocultaría por completo.

## 4. Pensamiento arquitectónico y trade-offs

- **Por qué no usar almacenamiento columnar para OLTP:** insertar o actualizar una fila a mitad de una tabla columnar comprimida obliga a reescribir **todos** los archivos de columna sincronizadamente; por eso los motores columnares agrupan inserciones en lotes o capas LSM en memoria antes de escribir bloques columnares inmutables.
- **Amplificación de latencia de cola (*Tail Latency Amplification*):** si una petición de usuario final hace 5 llamadas paralelas a microservicios internos y cada uno tiene $p_{99} = 1\text{s}$, la probabilidad de que el usuario sufra al menos una llamada lenta sube a $1 - 0.99^5 \approx 4.9\%$!

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: promediar percentiles de ventanas distintas `(p99_minuto1 + p99_minuto2) / 2`
// (matemáticamente inválido: distorsiona por completo la distribución real!).

// INCORRECTO 2: lanzar `SELECT SUM(...)` pesados sin índice sobre la tabla primaria OLTP en horas pico.

// CORRECTO: calcular percentiles sobre la muestra cruda (o histogramas HDR/buckets acumulativos) y aislar cargas OLAP.
```

### Errores frecuentes
- Definir alertas de disponibilidad usando "latencia promedio < 100 ms" dejando ciegos a los clientes más valiosos (que suelen tener más datos en su cuenta y sufren justamente el $p_{99}$).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar OLTP por filas:** para APIs CRUD de usuario, carritos, pagos y sesiones.
- **Usar OLAP columnar:** para reportes agregados, paneles de negocio, telemetría histórica y *data warehouses*.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./07-data-models-storage/oltp-vs-olap-columnar
go test -v -cover ./07-data-models-storage/oltp-vs-olap-columnar
```

Salida esperada:

```text
eu-oltp=4000 eu-olap=4000 p50=10ms mean=19.9ms p99=10ms
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [AoS vs SoA en caché de CPU (`06/memory-layout-alignment`)](../../06-performance/memory-layout-alignment/README.md) y [Procesamiento batch y stream](../../08-data-systems/batch-stream/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 01 (*OLTP vs OLAP, Systems of record vs derived data*), Cap. 02 (*Describing performance: average, median & percentiles*) y Cap. 04 (*Column-oriented storage & column compression*).
