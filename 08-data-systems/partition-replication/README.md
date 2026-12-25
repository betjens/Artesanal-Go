# Particionado y replicación (`partition-replication`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Cuando el volumen de datos o de tráfico supera la capacidad de un único nodo o estructura bloqueada, los sistemas de datos combinan dos mecanismos ortogonales que a menudo se confunden:
- **Particionado (*Sharding*):** divide el conjunto de claves en subconjuntos disjuntos para repartir carga de almacenamiento, memoria o contención de escritura.
- **Replicación:** mantiene copias redundantes de los **mismos** datos para tolerar fallos y servir lecturas adicionales.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **Enrutamiento determinista por hash (`partitionFor`):** calcula un hash `FNV-1a` de 32 bits sobre la clave y aplica `hash % uint32(len(partitions))`, garantizando que la misma clave caiga siempre en la misma partición sin estado central de búsqueda.
- **Copia primaria y réplica por partición:** cada `partition` contiene dos mapas (`primary` y `replica`). `put(key, value)` actualiza ambos mapas localmente antes de retornar, modelando conceptualmente una escritura replicada de forma síncrona dentro del proceso.

## 3. Casos de uso

- **Reducción de contención multi-núcleo (*Lock Striping* / *Sharded Maps*):** división de una caché o almacén concurrente en memoria en 16–64 particiones independientes con su propio `sync.RWMutex` (aplicado directamente en [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.md)).
- **Enrutamiento determinista sin directorio central (`FNV-1a`):** pasarelas de ingesta y workers particionados que dirigen todos los eventos de un mismo `TenantID` o `AccountID` al mismo shard garantizando orden por entidad sin consultar una tabla maestra en cada mensaje.
- **Separación entre particionado (capacidad) y replicación (redundancia):** diseño de topologías de datos donde cada shard escala horizontalmente el volumen de escrituras mientras sus copias `primary`/`replica` sostienen disponibilidad y caudal de lecturas.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Límite del esquema `hash mod N`:** funciona bien cuando el número de particiones $N$ es fijo (como shards en memoria de un solo proceso). Sin embargo, si $N$ cambia al añadir o quitar nodos en red, casi todas las claves cambian de partición provocando una tormenta de movimiento de datos (razón por la que los clústeres distribuidos usan *consistent hashing* o particiones lógicas fijas, que se estudian en el Hito 5).
- **Límites explícitos de la simulación local:**
  1. **No hay tolerancia a fallos real:** si el proceso Go termina o la máquina cae, tanto `primary` como `replica` desaparecen juntas.
  2. **No hay red ni *replication lag*:** en sistemas reales sobre TCP, escribir síncronamente en todas las réplicas sacrifica disponibilidad si una sola réplica cae, mientras que replicar asíncronamente introduce lecturas obsoletas (*stale reads*).
  3. **Hotspots (*workload skew*):** si el 90 % de las peticiones acceden a una única clave famosa (*celebrity key*), el hash partitioning no evita que esa partición concreta se sature.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: usar un hash no determinista entre ejecuciones o asumir que 0 particiones es válido.
// Tampoco debe afirmarse que dos mapas en la misma RAM ofrecen alta disponibilidad ante caída de nodo.

// CORRECTO: validar count >= 1 en el constructor y usar una función hash determinista (FNV-1a).
func newStore(count int) (*Store, error) {
    if count < 1 {
        return nil, errNoPartitions
    }
    // ...
}
```

### Errores frecuentes
- Creer que particionar datos mejora automáticamente la disponibilidad ante caídas (sin replicación, perder una de $N$ particiones hace fallar $1/N$ de las claves).
- Cambiar `count` sobre datos persistidos sin ejecutar un protocolo explícito de rebalanceo.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo en un solo proceso:** para dividir un gran `map` protegido por `RWMutex` en $8, 16 \text{ o } 64$ particiones independientes y reducir drásticamente la contención entre núcleos de CPU.
- **Evitarlo:** cuando el volumen cabe holgadamente en una sola estructura sin contención medible, o para consultas por rango de claves (el hash destruye el orden lexicográfico de las claves, haciendo ineficientes los *range scans*).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/partition-replication
go test -v -cover ./08-data-systems/partition-replication
```

Salida esperada:

```text
partition=2 primary=Ada replica=Ada
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Simulación de transacciones](../transaction-simulation/README.md), [Quorum](../../09-distributed-systems/quorum/README.md) y [Cloud Native Key-Value Store](../../projects/cloud-native-kv/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 06 (*Replication*: synchronous vs asynchronous) y Cap. 07 (*Sharding & Partitioning*: hash-based sharding, hotspots, `mod N` rebalancing problem).
  - **Libro 07 — *Cloud Native Go***: Cap. 4 (*Sharding*) y Cap. 5 (*Building a Cloud Native Key-Value Store*).
