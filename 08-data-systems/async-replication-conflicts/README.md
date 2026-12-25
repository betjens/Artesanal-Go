# Replicación asíncrona, Replication Lag y Vectores de Versión (`async-replication-conflicts`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

La unidad inicial [partition-replication](../partition-replication/README.md) actualizaba primario y réplica de forma síncrona en la misma llamada. En sistemas distribuidos geográficamente (**Libro 05 — *DDIA*, Cap. 06**), replicar síncronamente a todos los seguidores haría que una sola réplica lenta o desconectada bloqueara todas las escrituras. Por ello la mayoría de réplicas de lectura son **asíncronas**, lo que introduce dos desafíos arquitectónicos centrales:
1. **Anomalías por retraso de replicación (*Replication Lag*):** un usuario guarda su perfil en el líder e inmediatamente lee de una réplica atrasada donde su cambio aún no existe.
2. **Conflictos de escritura concurrente (*Multi-Leader / Leaderless*):** dos nodos aceptan escrituras independientes sobre la misma clave sin conocer la edición del otro.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Garantía *Read-Your-Writes* mediante token LSN (`AsyncPrimaryFollower`):**
   - Cada escritura en el líder asigna un *Log Sequence Number* monotónico (`leaderLSN`) y encola la mutación en `pendingLog`.
   - Si el cliente adjunta el `minLSN` de su última escritura (p. ej. en una cookie o token de sesión), `ReadConsistent(key, minLSN)` compara `followerLSN >= minLSN`: si la réplica ya alcanzó ese punto, sirve desde la réplica; si sigue atrasada, **enruta transparentemente al líder**.
2. **Detección exacta de concurrencia con Vectores de Versión (`VersionVector`):**
   - A diferencia de los relojes físicos (*wall-clock timestamps*), un `VersionVector` mantiene un contador lógico por réplica (`{"nodeA": 2, "nodeB": 1}`).
   - `CompareVersionVectors(a, b)`:
     - Si todos los contadores de `b` son `>=` que los de `a` (y al menos uno `>`), entonces `a` ocurrió causalmente **antes** que `b` (`"before"`): `b` puede sobrescribir a `a` sin pérdida de datos.
     - Si `a` tiene algún contador mayor que `b` **y** `b` tiene otro contador mayor que `a`, las ediciones fueron **concurrentes** (`"concurrent"`): existe un conflicto real (*siblings*) que `MergeSiblings` resuelve explícitamente (unión conmutativa estilo carrito de compras o CRDT) en lugar de descartar datos en silencio.

## 3. Casos de uso

- **Consistencia *Read-Your-Writes* guiada por LSN (`ReadConsistent`):** pasarelas API que leen de réplicas PostgreSQL/MySQL asíncronas para escalar tráfico, pero redirigen automáticamente al nodo primario si el `followerLSN` de la réplica aún no alcanzó el `minLSN` guardado en la sesión del usuario tras editar su perfil.
- **Detección causal de conflictos con Vectores de Versión (`VersionVector`):** bases multi-líder geodistribuidas y aplicaciones móviles *offline-first* que distinguen sobrescrituras secuenciales válidas (`"before"`) de ediciones genuinamente concurrentes (`"concurrent"`) sin depender de relojes físicos NTP desincronizados.
- **Fusión conmutativa de *siblings* frente a *Last Write Wins*:** carritos de compra de e-commerce, listas colaborativas o conjuntos de etiquetas que unen adiciones concurrentes (`MergeSiblings`) en lugar de descartar silenciosamente artículos ya confirmados al cliente.

## 4. Pensamiento arquitectónico: el peligro de *Last Write Wins (LWW)*

Muchos almacenes distribuidos resuelven conflictos eligiendo el mayor `time.Now()` físico (*Last Write Wins*). Según *DDIA Cap. 06 y Cap. 09*, **LWW descarta silenciosamente escrituras concurrentes confirmadas al cliente** porque los relojes NTP entre servidores tienen derivas (*clock skew*) de milisegundos o segundos: un nodo con el reloj atrasado 50 ms pierde todas sus escrituras frente a otro nodo aunque ocurrieran después en tiempo real. Solo es seguro usar LWW si las claves son inmutables (ej. UUID único por evento).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: redirigir un GET inmediatamente después de un POST a cualquier réplica asíncrona al azar
// sin pasar el LSN/posición de replicación requerida (el usuario cree que su cambio se perdió!).

// INCORRECTO 2: resolver escrituras concurrentes con `time.Now().UnixNano()` de máquinas distintas (LWW con pérdida silenciosa).

// CORRECTO: propagar el LSN causal para Read-Your-Writes y usar Version Vectors / reglas de dominio conmutativas para conflictos.
```

### Errores frecuentes
- Ignorar la anomalía *Monotonic Reads* (si un usuario refresca dos veces y cae primero en una réplica al día y luego en una réplica atrasada, ve "retroceder el tiempo"; se previene fijando al usuario a la misma réplica por hash de sesión o exigiendo `minLSN` creciente).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar líder único + *Read-Your-Writes* por LSN:** en el 90 % de aplicaciones web con réplicas de lectura.
- **Usar replicación multi-líder / Vectores de Versión:** solo cuando sea imprescindible aceptar escrituras desconectadas (offline) o en múltiples regiones sin cruzar el océano en cada escritura.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/async-replication-conflicts
go test -v -cover ./08-data-systems/async-replication-conflicts
```

Salida esperada:

```text
stale-found=false ryw=(Architect from leader) relation=concurrent merged=coffee+milk
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Particionado y replicación](../partition-replication/README.md) y [Aislamiento MVCC](../mvcc-isolation-anomalies/README.md).
- **Siguiente paso:** [Consistent Hashing y Hotspots](../consistent-hashing-rebalance/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 06 (*Problems with Replication Lag: Read-your-writes, Multi-leader conflict resolution, Detecting concurrent writes & Version vectors*).
