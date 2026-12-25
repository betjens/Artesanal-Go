# 09 — Sistemas distribuidos (`09-distributed-systems`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Dominar los mecanismos de coordinación, tiempo lógico, consenso y enrutamiento en sistemas distribuidos con Go: descubrimiento de servicios, quórums de mayoría estricta, relojes de Lamport y **fencing tokens** frente a pausas de proceso/GC, la máquina de estados del protocolo de consenso **Raft** verificada sobre una red fake determinista con particiones, y balanceo de carga del lado cliente con *pickers* conscientes de liderazgo y carga en vuelo.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Descubrimiento de servicios y round-robin (`service-discovery`)](service-discovery/README.md) | Fundamentos | Implementado y probado |
| 2 | [Quorum (`quorum`)](quorum/README.md) | Fundamentos | Implementado y probado |
| 3 | [Relojes lógicos, pausas y Fencing Tokens (`logical-clocks-leases`)](logical-clocks-leases/README.md) | Profundización | Implementado y probado |
| 4 | [Consenso Raft sobre red fake determinista (`raft-consensus-sim`)](raft-consensus-sim/README.md) | Avanzado | Implementado y probado |
| 5 | [Balanceo del lado cliente y Pickers (`client-load-balancer`)](client-load-balancer/README.md) | Profundización / Avanzado | Implementado y probado |

## Prerrequisitos

- [04 — Concurrencia](../04-concurrency/README.md) y [08 — Sistemas de datos](../08-data-systems/README.md).

## Casos de uso

- **Descubrimiento dinámico y reparto round-robin (`service-discovery`):** catálogos de instancias vivas para que clientes internos en entornos con autoescalado o despliegues continuos enruten peticiones sin IPs fijas, eliminen nodos caídos sin desajustar cursores y prueben conmutación con *fakes* en memoria.
- **Quórums de mayoría estricta (`quorum`):** validación de intersección ($\lfloor n/2 \rfloor + 1$) en elecciones de líder, confirmaciones de clústeres impares (3 o 5 nodos) y lecturas/escrituras $R + W > N$ en almacenes sin líder para impedir decisiones divididas (*split-brain*).
- **Relojes lógicos y *fencing tokens* (`logical-clocks-leases`):** ordenación causal de eventos entre máquinas con desfase NTP mediante relojes de Lamport y protección de almacenamiento compartido (facturación, partición primaria) frente a escritores pausados por GC (*zombie leaders*).
- **Consenso Raft determinista (`raft-consensus-sim`):** replicación tolerante a fallos de metadatos críticos y catálogos de configuración (`RPO = 0`), verificando elección por términos, restricción de completitud de log (§5.4.1) y truncado de sufijos huérfanos tras particiones de red sin `time.Sleep`.
- **Balanceo del lado cliente con *pickers* (`client-load-balancer`):** enrutamiento inteligente en SDKs RPC/HTTP internos que dirigen mutaciones exclusivamente al líder Raft saludable y reparten lecturas entre los seguidores sanos con menos peticiones en vuelo (*Least-In-Flight*).

## Pensamiento de arquitectura

Distribuir un sistema introduce **fallos parciales, retrasos no acotados de red y pausas impredecibles**:
1. Nunca confíes en `time.Now()` físico entre máquinas distintas para decidir causalidad o seguridad de un bloqueo; usa relojes lógicos/términos monotónicos y *fencing tokens* validados por el almacenamiento destino.
2. Desacopla la máquina de estados del protocolo (ej. `RaftNode`) del transporte de red para poder probar particiones, pérdidas de paquetes y reelecciones de forma 100 % determinista en microsegundos sin `time.Sleep`.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./09-distributed-systems/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (100 % biblioteca estándar).
- **Fakes incluidos:** `Registry` (descubrimiento en memoria), `FakeCluster` (transporte de red simulado con corte bidireccional `Isolate` y restauración `HealAll` para Raft) y `ClientBalancer` (topología local).

## Secciones relacionadas y referencias

- Relacionado con: [07 — Commit Log segmentado](../07-data-models-storage/segmented-commit-log/README.md), [08 — Replicación asíncrona](../08-data-systems/async-replication-conflicts/README.md), [10 — Redes y comunicación](../10-networking-communication/README.md) y [13 — Resiliencia](../13-resilience-scalability/README.md).
- **Bibliografía:** [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 01, 07, 08 y 09); [Libro 05 — *Designing Data-Intensive Applications*](../references/books.md) (Cap. 08, 09 y 10).
