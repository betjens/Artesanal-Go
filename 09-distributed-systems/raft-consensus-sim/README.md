# Consenso Distribuido y Máquina de Estados Raft sobre Red Fake (`raft-consensus-sim`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En [quorum](../quorum/README.md) vimos que una mayoría estricta ($n/2 + 1$) garantiza intersección, pero no evita por sí sola que dos líderes de épocas distintas o con logs divergentes corrompan el estado. **Raft** (**Libro 03 — *Distributed Services with Go*, Cap. 08** y **Libro 05 — *DDIA*, Cap. 10**) descompone el consenso de máquinas de estado replicadas en tres subproblemas comprensibles: **elección de líder por términos**, **replicación de log ordenada** y **reglas estrictas de seguridad (*safety invariants*)**.

## 2. Estados e invariantes de Raft implementadas

En [main.go](main.go), cada `RaftNode` transita entre `RoleFollower`, `RoleCandidate` y `RoleLeader` respetando las invariantes clave del protocolo:
1. **Election Safety (máximo 1 líder por término):** cada nodo vota como máximo una vez por `CurrentTerm` (`VotedFor`) y exige mayoría estricta (`len(cluster)/2 + 1`).
2. **Monotonicidad de Términos y *Step-Down* inmediato:** los términos actúan como reloj lógico ([logical-clocks-leases](../logical-clocks-leases/README.md)). En cuanto un candidato o líder aislado observa un mensaje con `remoteTerm > CurrentTerm`, actualiza su término y **cede inmediatamente el rol a `RoleFollower`**.
3. **Restricción de completitud del votante (*Raft §5.4.1*):** en `HandleVoteRequest`, un votante **niega su voto** a cualquier candidato cuyo último registro de log sea más antiguo (`LastLogTerm < myLastTerm`, o igual término con menor longitud). Así, ningún nodo atrasado puede convertirse en líder y borrar entradas ya confirmadas por una mayoría (verificado en `TestRaftVoterRejectsCandidateWithOutdatedLog`).
4. **Log Matching y Truncado de Sufijos No Confirmados (*Raft §5.3*):** durante una partición de red, un antiguo líder aislado en minoría puede añadir entradas locales que jamás alcanzan quórum. Al sanar la red, `HandleAppendEntries` del nuevo líder retrocede hasta `PrevLogIndex` coincidente y sobrescribe limpiamente el sufijo huérfano sin tocar ninguna entrada confirmada.

## 3. Simulación determinista sobre `FakeCluster` (Cero `time.Sleep`)

Siguiendo la filosofía de pruebas deterministas de sistemas distribuidos:
- La lógica de protocolo (`HandleVoteRequest`, `HandleAppendEntries`) es una **máquina de estados pura** desacoplada de sockets TCP y timers del sistema operativo.
- `FakeCluster` actúa como adaptador/fake de red que permite cortar enlaces bidireccionalmente (`Isolate("n1")`) y restaurarlos (`HealAll()`) para reproducir particiones de red y *split-brain* frustrado en menos de 1 milisegundo.

## 4. Casos de uso

- **Planos de control y catálogos de configuración crítica (*Election Safety*):** elección de un único coordinador activo por término en almacenes estilo `etcd`, Consul o metadatos de clústeres Kubernetes donde dos líderes simultáneos corromperían el estado global.
- **Replicación con cero pérdida de escrituras confirmadas (*Raft §5.4.1 Log Completeness*):** registros financieros, colas transaccionales o gestores de *leases* (`RPO = 0`) donde un nodo reiniciado o atrasado tiene prohibido ganar la elección y sobrescribir comandos ya confirmados por quórum.
- **Recuperación limpia tras particiones entre centros de datos o racks (*Step-Down* y *Raft §5.3*):** cuando un antiguo líder aislado en minoría vuelve a conectarse, cede inmediatamente el liderazgo al observar un `CurrentTerm` superior y trunca sus escrituras locales no confirmadas para converger con el nuevo líder.
- **Pruebas deterministas de inyección de fallos en CI (`FakeCluster`):** validación en microsegundos de secuencias complejas de corte y reconexión de red (`Isolate` / `HealAll`) sobre máquinas de estado de protocolo puras, eliminando la fragilidad de puertos TCP reales y `time.Sleep`.

## 5. Pensamiento arquitectónico, límites y trade-offs

- **Coste del consenso fuerte:** cada escritura linealizable en Raft requiere al menos un viaje de ida y vuelta de red a una mayoría de nodos y escritura durable en disco antes de responder al cliente; por eso se usa para **metadatos críticos, coordinación y logs replicados consistentes**, no para telemetría efímera de altísimo volumen.
- **Límites de esta implementación educativa frente a `hashicorp/raft` o `etcd/raft`:**
  - En producción, `CurrentTerm`, `VotedFor` y `Log` deben persistirse con `fsync` (p. ej. sobre [segmented-commit-log](../../07-data-models-storage/segmented-commit-log/README.md)) **antes** de responder a cualquier RPC.
  - Un motor completo añade además *election timeouts* aleatorizados (ej. `150ms–300ms` para evitar votos divididos), *log compaction / snapshotting* (`InstallSnapshot`), lecturas linealizables con *ReadIndex* y cambios dinámicos de membresía (*Joint Consensus*).

## 6. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: otorgar voto a cualquier candidato con `req.Term >= myTerm` sin comparar quién tiene el log más al día!
// Un nodo recién reiniciado o desconectado ganaría la elección y borraría escrituras ya confirmadas al usuario.

// INCORRECTO 2: permitir que un líder responda "commit exitoso" al cliente antes de recibir ACK de la mayoría.

// CORRECTO: exigir `candidateUpToDate` en RequestVote y mayoría de ACKs del término actual antes de avanzar CommitIndex.
```

### Errores frecuentes
- Configurar clústeres Raft con número par de nodos (4 nodos exige 3 vivos igual que 3 nodos: no gana tolerancia a caídas).
- Probar consenso solo con sockets reales y `time.Sleep(500 * time.Millisecond)`, haciendo imposible reproducir intercalados exactos de partición.

## 7. Cuándo usarlo / Cuándo evitarlo

- **Usar consenso (Raft / etcd):** para elección de líder con estado consistente, catálogos de configuración crítica y replicación tolerante a fallos sin pérdida de escrituras confirmadas (`RPO = 0`).
- **Evitar implementar tu propio Raft en producción:** usa esta máquina de estados para comprender profundamente sus invariantes y poder operar/depurar implementaciones probadas en batalla.

## 8. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/raft-consensus-sim
go test -v -cover ./09-distributed-systems/raft-consensus-sim
```

Salida esperada:

```text
leader-n1=true committed=true n3-log=[set k=v1]
```

## 9. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Quorum](../quorum/README.md), [Relojes lógicos y Fencing Tokens](../logical-clocks-leases/README.md) y [Commit Log Segmentado](../../07-data-models-storage/segmented-commit-log/README.md).
- **Siguiente paso:** [Balanceo del lado cliente con Pickers](../client-load-balancer/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 08 (*Distributed Coordination & Consensus: Raft fundamentals, leader election & log replication*).
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 09 y Cap. 10 (*Linearizability & Consensus algorithms, Epoch numbering and quorums*).
