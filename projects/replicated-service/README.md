# Replicated Service

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance y Requisitos

Servicio HTTP clave-valor respaldado por un **clúster local determinista de 3 nodos (`n1`, `n2`, `n3`)** con elección de líder por términos monótonos, replicación por quórum de mayoría (`>= 2 de 3`), detección de aislamiento con *failover* transparente del coordinador/cliente, *step-down* y convergencia al sanar particiones de red, y balanceo de lecturas *Least-In-Flight* / *round-robin* sobre seguidores saludables.

- **Requisitos:** Go 1.27 (`module artesanal-go`). 100 % biblioteca estándar (`net/http`, `encoding/json`, `sync`), cero dependencias externas, cero variables globales mutables y cero esperas de reloj en pruebas.

## Arquitectura

```text
API HTTP (:8094)
   ├─► GET /cluster/status ──► Instantánea de líder, término, quórum y estado por nodo
   ├─► PUT /items/{key}    ──► Coordinador de Escritura -> Líder Activo -> AppendEntries (>= 2/3 ACKs)
   │                             └─► Si el líder queda aislado: dispara elección (term + 1) en {n2, n3}
   └─► GET /items/{key}    ──► Picker de Cliente (Least-In-Flight + Round-Robin en Followers)
                                 └─► Fallback automático al Líder si no quedan seguidores sanos
```

## Decisiones de diseño

1. **Confirmación estricta por mayoría (`CommitIndex`):** una propuesta añadida al log del líder solo avanza `CommitIndex` y actualiza el mapa materializado `Store` cuando al menos `2 de 3` nodos saludables y conectados confirman `AppendEntries` en el término vigente. Un líder aislado en minoría no puede confirmar escrituras.
2. **Elección inspirada en Raft y truncado de sufijos no confirmados:** los votantes otorgan como máximo un voto por término y exigen que el log del candidato sea al menos tan reciente (`lastLogTerm`, `lastLogIndex`) como el propio. Cuando un antiguo líder aislado vuelve a conectarse (`ReconnectNode`), observa un término superior, ejecuta *step-down* inmediato a `follower`, trunca cualquier entrada minoritaria no confirmada y converge exactamente al log confirmado del nuevo líder.
3. **Balanceador de cliente consciente de rol y carga (*Least-In-Flight*):** las mutaciones van exclusivamente al líder, mientras que las lecturas se reparten entre seguidores saludables conectados con menor carga en vuelo (desempatando circularmente) y caen en *fallback* hacia el líder únicamente si todos los seguidores están indisponibles.
4. **Red simulada determinista sin temporizadores aleatorios:** la matriz de conectividad (`IsolateNode`, `ReconnectNode`, `HealAll`, `SetNodeHealthy`) permite reproducir particiones de red y elecciones en microsegundos con 100 % de determinismo.

## Conceptos combinados

- [Lecturas y escrituras por quórum de mayoría](../../09-distributed-systems/quorum/README.md)
- [Simulación determinista de consenso Raft (elección, términos y logs)](../../09-distributed-systems/raft-consensus-sim/README.md)
- [Descubrimiento de servicios y salud de instancias](../../09-distributed-systems/service-discovery/README.md)
- [Balanceador de carga del lado cliente consciente de rol](../../09-distributed-systems/client-load-balancer/README.md)
- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)

## Casos de uso

- **Catálogos de configuración crítica, *service registries* y gestores de *leases* (Quórum `>= 2/3`):** garantizar que ninguna escritura confirmada se pierda ante la caída o aislamiento de un nodo y que un líder aislado en minoría jamás confirme estado divergente (*split-brain*).
- **Escalado horizontal de lecturas con routing consciente del rol (*Picker* Leader / Follower):** enviar el 100 % de las mutaciones al líder vigente mientras las consultas de lectura se reparten con *Least-In-Flight* entre seguidores saludables.
- **Pruebas deterministas de caos y particiones de red:** validar *failover*, elección por términos y truncado de logs no confirmados (`step-down`) en milisegundos dentro de CI antes de llevar protocolos distribuidos a producción.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/replicated-service
```

Escucha por defecto en `:8094` (configurable con `REPLICATED_ADDR`), aplicando `ReadHeaderTimeout: 5s`, `ReadTimeout: 10s`, `WriteTimeout: 10s`, `IdleTimeout: 60s` y apagado limpio mediante `signal.NotifyContext`.

Prueba manual desde otra terminal:

```powershell
Invoke-RestMethod -Uri http://localhost:8094/cluster/status
Invoke-RestMethod -Method Put -Uri http://localhost:8094/items/feature-x -ContentType 'application/json' -Body '{"value":"enabled"}'
Invoke-RestMethod -Uri http://localhost:8094/items/feature-x
```

## Pruebas

```powershell
go test -v -race -cover ./projects/replicated-service
```

`cluster_test.go` valida:
- Replicación por quórum en `n1`, `n2`, `n3`, reparto equitativo de lecturas entre seguidores `n2` y `n3`, selección *Least-In-Flight* ante carga asimétrica y *fallback* al líder `n1`.
- Rechazo de escritura (`ErrQuorumNotReached`) sobre el líder `n1` aislado en minoría sin contaminar `CommittedData`.
- Elección automática de nuevo líder en `term + 1` dentro de la mayoría `{n2, n3}`, *failover* transparente del cliente y convergencia total (`step-down` + truncado de entrada huérfana) al reconectar `n1`.
- Contrato HTTP completo (`GET /cluster/status`, `PUT /items/{key}`, `GET /items/{key}`, `404 Not Found` y `503 Service Unavailable` sin quórum) usando `httptest`.

## Observabilidad y Seguridad

- **Inspección de topología en tiempo real:** `GET /cluster/status` expone `leader_id`, `term`, `quorum_size`, `commit_index`, `log_length`, `healthy`, `isolated` y datos confirmados de cada réplica.
- **Validación HTTP y timeouts:** límite de cuerpo de 16 KiB con `http.MaxBytesReader`, rechazo de campos desconocidos con `DisallowUnknownFields()` y timeouts de lectura/escritura/inactividad en `http.Server`.

## Límites explícitos del modo local/fake

- Los tres nodos (`n1`, `n2`, `n3`) y su matriz de red se ejecutan en memoria dentro de un único proceso Go para permitir pruebas deterministas de particiones y consenso sin contenedores externos.
- No persiste el log de consenso ni `VotedFor` en disco (`fsync`), ni utiliza transporte RPC TCP entre procesos distintos, ni implementa compactación por *snapshots* o cambios dinámicos de membresía.
- Las lecturas servidas por seguidores reflejan el estado confirmado en memoria pero, en un sistema distribuido real con latencia de red asíncrona, requerirían *ReadIndex* o *leader leases* para garantizar linearizabilidad estricta.

## Bibliografía

Consultar el [Catálogo bibliográfico](../../references/books.md):
- **Libro 03 — *Distributed Services with Go* (Travis Jeffery):** Cap. 7 (*Server-to-Server Service Discovery*), Cap. 8 (*Coordinate Your Services with Consensus / Raft*) y Cap. 9 (*Discover Servers and Load Balance from the Client*).
- **Libro 05 — *Designing Data-Intensive Applications* (Martin Kleppmann):** Cap. 05 (*Replication: Leaders, Followers & Quorums*), Cap. 08 (*The Trouble with Distributed Systems: Network Partitions*) y Cap. 09 (*Consistency and Consensus*).
