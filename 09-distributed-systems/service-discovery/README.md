# Descubrimiento de servicios y round-robin (`service-discovery`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En entornos dinámicos las direcciones IP y puertos de las instancias cambian continuamente por escalado, despliegues o reinicios; codificar direcciones fijas en los clientes rompe la comunicación. Un **registro de descubrimiento de servicios** mantiene el conjunto vivo de destinos disponibles y permite a un selector de balanceo (aquí **round-robin**) repartir solicitudes equitativamente entre ellos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go), `Registry` implementa un catálogo local seguro para concurrencia (`sync.Mutex`) que actúa también como **fake en memoria** de sistemas externos de descubrimiento (como Serf, Consul o DNS SRV):
- **`Register(endpoint)`:** rechaza cadenas vacías e inserta el destino de forma **idempotente** (registrar dos veces el mismo endpoint no lo duplica ni sesga su peso en el turno).
- **`Next()`:** selecciona `endpoints[next]` y avanza el cursor circular `(next + 1) % len(endpoints)`.
- **`Remove(endpoint)`:** elimina el destino y **ajusta el índice `next`** si el elemento borrado estaba antes del cursor o al final del slice, evitando saltarse un servidor o salirse de rango (`index out of range`).

## 3. Casos de uso

- **Registro idempotente de instancias efímeras (`Register`):** contenedores o workers en grupos de autoescalado que anuncian su dirección al arrancar o al renovar *heartbeats* sin duplicar entradas ni sesgar el peso del balanceo ante reintentos de red.
- **Balanceo round-robin del lado cliente (`Next`):** selectores locales en SDKs HTTP o gRPC que reparten tráfico homogéneo de forma equitativa entre réplicas simétricas sin pasar por un balanceador central adicional.
- **Drenaje dinámico y *fakes* deterministas en pruebas (`Remove`):** expulsión en caliente de instancias que fallan *health checks* o entran en despliegue gradual (*rolling update*) reajustando el cursor circular sin pánicos ni turnos perdidos, además de servir como doble en memoria para pruebas unitarias sin levantar Consul o DNS externos.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Registro != Salud:** estar registrado en una lista solo indica que la instancia existió en algún momento. En producción, el descubrimiento debe combinarse con **expiración por *leases*/TTL**, **sondas de salud activas (*health checks*)** y **failover/circuit breaking** (ver [API resiliente](../../13-resilience-scalability/resilient-api/README.md)).
- **Límites de Round-Robin puro:** asume que todas las instancias tienen la misma capacidad y que todas las peticiones cuestan lo mismo. Si una petición pesada ralentiza a `service-b`, round-robin seguirá enviándole el 50 % del tráfico (frente a estrategias como *least-loaded* o *ewma latency*).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: borrar un elemento del slice sin reajustar el cursor `next`
// provoca panic si `next == len(endpoints)` o se salta el turno del siguiente destino.
registry.endpoints = append(registry.endpoints[:i], registry.endpoints[i+1:]...)

// CORRECTO: ajustar `next` al acortar el slice bajo el mismo mutex.
if index < registry.next {
    registry.next--
}
if registry.next >= len(registry.endpoints) {
    registry.next = 0
}
```

### Errores frecuentes
- Permitir registros duplicados del mismo endpoint accidentalmente, dándole el doble de tráfico sin intención.
- Leer o modificar el slice de endpoints concurrentemente desde goroutines de actualización y de petición sin mutex.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** cuando las cargas por solicitud son homogéneas, las instancias son simétricas y necesitas un reparto simple y predecible en memoria.
- **Evitarlo:** cuando las solicitudes tienen costes muy dispares o las instancias tienen capacidades heterogéneas sin pesos ni métricas de latencia.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./09-distributed-systems/service-discovery
go test -v -cover ./09-distributed-systems/service-discovery
```

Salida esperada:

```text
route: service-a
route: service-b
route: service-a
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Quorum](../quorum/README.md) y [API resiliente (failover y circuit breaker)](../../13-resilience-scalability/resilient-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 07 (*Service Discovery: registration & lookup*) y Cap. 09 (*Load Balancing: client-side load balancing & round-robin pickers*).
  - **Libro 07 — *Cloud Native Go***: Cap. 8 y Cap. 9 (*Service redundancy & routing*).
