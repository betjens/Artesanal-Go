# Consistent Hashing, Rebalanceo y Mitigación de Hotspots (`consistent-hashing-rebalance`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En [partition-replication](../partition-replication/README.md) advertimos el talón de Aquiles de `hash(key) % N`: si el clúster pasa de $N=4$ a $N=5$ nodos, el resto de la división entera cambia para **casi el 80 % de las claves** ($\approx \frac{N-1}{N}$), desatando una avalancha de red al migrar datos. Según **Libro 05 (*Designing Data-Intensive Applications*, Cap. 07)**, **Consistent Hashing con nodos virtuales (*vnodes*)** reduce las claves movidas al mínimo teórico ($\approx \frac{1}{N_{\text{nuevo}}}$), mientras que la técnica de **división de claves (*key splitting / salting*)** alivia *hotspots* extremos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Anillo de Hash Consistente con `vnodes` (`ConsistentHashRing`):**
   - El espacio de salida de `FNV-1a` (`0 .. 2^32 - 1`) se modela como un círculo ordenado.
   - Cada nodo físico registra `vnodes` posiciones dispersas en el anillo (`hash("node-a#0") .. hash("node-a#127")`), evitando que un nodo reciba por mala suerte un arco mucho más grande que otro.
   - `NodeFor(key)` busca binariamente (`sort.Search`) el primer punto del anillo `>= hash(key)` (envolviendo al índice `0` al cruzar el final). Al insertar un 5.º nodo, este solo reclama segmentos pequeños repartidos equitativamente entre los 4 existentes (~20 % de las claves).
2. **Alivio de *Hotspots* / *Celebrity Keys* (`HotKeySplitter`):**
   - Ni `mod N` ni *Consistent Hashing* evitan por sí solos que **una única clave viral** (`"viral-post-99"` con 100 000 escrituras/seg) caiga siempre en la misma partición.
   - Añadir un sufijo determinista acotado (`#0` a `#3`) reparte las escrituras entre 4 particiones distintas, a cambio de que la lectura sume las 4 subclaves (`ReadTotal`).

## 3. Casos de uso

- **Escalado elástico de cachés y nodos con estado (`ConsistentHashRing`):** clústeres de caché distribuida (estilo Memcached/`groupcache`), almacenamiento clave-valor y enrutadores de actores WebSocket que añaden o retiran nodos migrando solo $\approx 1/N$ de las claves en vez de provocar un `80 %` de *cache misses* simultáneos (`mod N`).
- **Equilibrio uniforme mediante nodos virtuales (`vnodes`):** reparto homogéneo del anillo entre servidores físicos y dispersión equitativa de la carga de un nodo caído entre todos sus vecinos en lugar de saturar a uno solo.
- **Mitigación de *Hotspots* / *Celebrity Keys* (`HotKeySplitter`):** división determinista con sufijos (`#0..#3`) para contadores de publicaciones virales, votaciones en directo o SKUs en ofertas relámpago (*flash sales*) cuyas escrituras saturarían una única partición física.

## 4. Pensamiento arquitectónico y trade-offs

- **Alternativa moderna en bases de datos (*Fixed number of logical partitions*):** muchos sistemas (como Redis Cluster o Elasticsearch) crean de entrada un número fijo alto de particiones lógicas ($P = 1024 \text{ o } 16384$, mucho mayor que el número de nodos) usando `hash(key) % P`, y cuando entra un nodo nuevo simplemente reasignan **particiones completas** a ese nodo en una tabla de metadatos. El anillo con *vnodes* brilla especialmente cuando se desea enrutamiento algorítmico con metadatos mínimos.
- **Trade-off del *Key Splitting*:** multiplica por $k$ el coste de lectura y exige saber qué claves son calientes para no pagar ese sobrecoste en el 99.9 % de claves frías normales.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: usar `hash(key) % len(currentNodes)` directamente contra la lista viva de servidores de caché:
// cuando cae 1 de 10 servidores, el 90% de la caché da cache-miss simultáneo y tumba la base de datos primaria!

// INCORRECTO 2: anillo de Consistent Hashing con 1 solo punto por nodo físico (sin vnodes):
// produce un reparto muy desigual del anillo y al caer 1 nodo vuelca el 100% de su carga sobre un único vecino.

// CORRECTO: anillo con >= 64–128 vnodes por nodo físico (o tabla fija de particiones lógicas).
```

### Errores frecuentes
- Usar un orden no determinista al empatar dos puntos de hash en el anillo.
- Aplicar *key splitting* a todas las claves del sistema sin detección de *skew*, encareciendo innecesariamente las lecturas simples.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *Consistent Hashing*:** al repartir claves dinámicamente entre nodos que entran o salen del clúster.
- **Evitar particionado por hash puro** si tu patrón dominante son consultas por rango (`WHERE key BETWEEN 'a' AND 'd'`), donde conviene particionado por rangos o clave compuesta `(partition_key, sort_key)`.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/consistent-hashing-rebalance
go test -v -cover ./08-data-systems/consistent-hashing-rebalance
```

Salida representativa:

```text
moved(4->5 of 1000): modN=796 ring=199
```

*(Observa la diferencia empírica exacta: `79.6 %` de claves movidas con `mod N` frente a `19.9 %` con el anillo consistente).*

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Particionado y replicación](../partition-replication/README.md).
- **Siguiente paso:** [Ventanas Stream, CDC y Gobernanza de datos](../stream-windows-cdc/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 07 (*Partitioning by Hash of Key, Consistent Hashing, Skewed Workloads and Relieving Hot Spots, Rebalancing Strategies*).
