# Balanceo de carga del lado cliente y Pickers por rol/carga (`client-load-balancer`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

El round-robin simple de [service-discovery](../service-discovery/README.md) trata a todos los servidores y peticiones como idénticos. En sistemas replicados con consenso como Raft (**Libro 03 — *Distributed Services with Go*, Cap. 09**), los nodos **no son simétricos**: solo el **Líder** puede aceptar escrituras, mientras que los **Seguidores** pueden descargar lecturas. Además, algunas consultas tardan más que otras. Un **balanceador del lado cliente con *picker* consciente de topología, salud y peticiones en vuelo (*Least-In-Flight*)** elimina saltos intermedios innecesarios.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `ClientBalancer` separa la topología conocida (`ServerEndpoint{Address, IsLeader, Healthy, InFlight}`) de la política de selección (`Pick(op OperationKind)`):
1. **Afinidad por tipo de operación (`OpWrite` vs `OpRead`):**
   - `OpWrite` selecciona únicamente al nodo `IsLeader && Healthy`. Si el líder cae hasta que Raft elija otro, falla rápido con `ErrNoHealthyTarget` en vez de enviar escrituras inútiles a seguidores de solo lectura.
   - `OpRead` busca entre los **seguidores saludables** aquel con menor `InFlight` (desempatando circularmente con `rrCursor`), y solo recurre al líder como *fallback* si todos los seguidores están indispuestos.
2. **Contabilidad segura del ciclo de petición (`releaseFn`):**
   - `Pick` incrementa `InFlight` al asignar el destino y devuelve un closure `done()` protegido con `sync.Once` para decrementar `InFlight` exactamente una vez en `defer done()`.

## 3. Casos de uso

- **Separación de escrituras al líder y lecturas a seguidores (`OpWrite` vs `OpRead`):** clientes internos de almacenes replicados con Raft/etcd o brokers de eventos que envían mutaciones (`Produce`) directo al líder primario —fallando rápido con `ErrNoHealthyTarget` durante una reelección— y descargan consultas (`Consume`) en réplicas de lectura con *fallback* automático al líder si caen todos los seguidores.
- **Selección *Least-In-Flight* ante consultas de coste heterogéneo:** *custom pickers* en SDKs gRPC (`balancer.Picker`) o clientes HTTP de bases de datos analíticas donde una réplica ocupada en escaneos lentos es esquivada automáticamente a favor del seguidor saludable con menos peticiones concurrentes.
- **Contabilidad exacta de concurrencia en vuelo (`releaseFn` con `sync.Once`):** instrumentación y control de carga por destino en clientes de alto caudal donde reintentos, cancelaciones de contexto o rutas de error múltiples no deben jamás dejar contadores `InFlight` negativos ni fugados.

## 4. Pensamiento arquitectónico: Client-Side vs Proxy Load Balancing

| Enfoque | Ventajas | Trade-offs |
|---|---|---|
| **Balanceo del lado cliente (`ClientBalancer`)** | Cero salto de red extra (*no single point of failure* del proxy) y conocimiento semántico directo de la operación (`Produce` -> Líder, `Consume` -> Seguidor) | Acopla lógica de descubrimiento/topología en los SDKs cliente |
| **Balanceador / Proxy externo (L4/L7, Nginx/Envoy)** | Clientes muy simples que hablan con una sola VIP/DNS; útil para clientes externos no confiables | Salto de red adicional y el proxy genérico suele desconocer qué nodo es el líder Raft de una partición concreta |

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: balancear escrituras en round-robin sobre todo el clúster Raft
// (2 de cada 3 peticiones fallan en seguidores o requieren redirección interna extra).

// INCORRECTO 2: olvidar `defer done()` o permitir que llamar `done()` dos veces deje `InFlight` negativo.

// CORRECTO: separar OpWrite/OpRead, filtrar `!Healthy` y proteger `releaseFn` con `sync.Once`.
```

### Errores frecuentes
- Enviar lecturas a seguidores sin considerar si el llamador exige consistencia linealizable o *Read-Your-Writes* (combínalo con el filtro `minLSN` visto en [08/async-replication-conflicts](../../08-data-systems/async-replication-conflicts/README.md)).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en comunicación servicio-a-servicio dentro de tu infraestructura controlada con topología líder-seguidor o latencias variables por petición.
- **Evitarlo:** en clientes públicos externos (navegadores/móviles), que nunca deben conocer la topología interna de IPs de tus nodos sino entrar a través de un *gateway* o proxy inverso ([15 — Nginx](../../15-configuration-deployment/README.md)).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/client-load-balancer
go test -v -cover ./09-distributed-systems/client-load-balancer
```

Salida esperada:

```text
write->node-1:8400 read1->node-2:8400 read2->node-3:8400
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Descubrimiento de servicios y round-robin](../service-discovery/README.md) y [Consenso Raft](../raft-consensus-sim/README.md).
- **Siguiente paso:** [gRPC y Protocol Buffers](../../10-networking-communication/grpc-protobuf/README.md) y [API resiliente (failover)](../../13-resilience-scalability/resilient-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 09 (*Load Balancing: strategies, client-side load balancing, server discovery & pickers routing writes to leader and reads to followers*).
