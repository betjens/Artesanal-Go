# Ventanas Stream (Event Time), CDC, Corrección End-to-End y Gobernanza (`stream-windows-cdc`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Ampliando [batch-stream](../batch-stream/README.md), un sistema real de flujos derivados (**Libro 05 — *DDIA*, Cap. 12, 13 y 14**) debe resolver cuatro problemas que aparecen en cuanto intervienen redes, dispositivos desconectados, múltiples almacenes y datos personales:
1. **Change Data Capture (CDC):** mantener índices secundarios, cachés y vistas analíticas sincronizados capturando un flujo ordenado de cambios desde el sistema de registro primario en lugar de hacer escrituras duales propensas a desincronización.
2. **Event Time vs Processing Time:** si un móvil estuvo sin señal o un worker se reinició 3 minutos, agrupar por el reloj local de llegada (*processing time*) falsifica las métricas creando picos artificiales.
3. **Corrección End-to-End (Idempotencia):** como las redes reintentan entregas (*at-least-once*), el consumidor debe deduplicar por `EventID` único.
4. **Ética, consentimiento y propagación de borrado (*DDIA Cap. 14*):** los datos derivados también tienen responsabilidades de privacidad (consentimiento explícito y supresión efectiva cuando un usuario revoca/elimina su cuenta).

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **Asignación a ventana por `EventTime`:** `event.EventTime.UTC().Truncate(windowSize)` ubica un evento ocurrido a las `10:00:40` dentro de la ventana `[10:00, 10:01)`, incluso si llegó al procesador a las `10:03:00`.
- **Watermarks (`AdvanceWatermark`):** como los eventos pueden llegar desordenados, una marca de agua $W$ declara el umbral de corte a partir del cual una ventana histórica se considera cerrada; cualquier evento posterior con `EventTime < W` se contabiliza explícitamente en `lateDropped` (o se desvía a una cola de reconciliación).
- **Idempotencia (`seenEventIDs`):** procesar dos veces `"cdc-1"` produce exactamente el mismo estado derivado.
- **Gobernanza y borrado en vistas derivadas (`ConsentRegistry` y `EraseSubject`):** rechaza eventos de sujetos sin consentimiento activo y permite revertir/purgar las contribuciones individuales de un sujeto en el estado derivado cuando ejerce su derecho de supresión.

## 3. Casos de uso

- **Sincronización de vistas derivadas vía CDC (sin *Dual Writes*):** propagación ordenada de cambios desde la tabla *Outbox* o el WAL de PostgreSQL hacia índices de búsqueda, cachés Redis y almacenes OLAP sin carreras de desincronización entre almacenes.
- **Ventanas por `EventTime` y *Watermarks* (`AdvanceWatermark`):** tarificación SaaS por consumo por minuto, telemetría de flotas/móviles con reconexión diferida y SLAs contractuales que asignan cada evento a su minuto real de ocurrencia contabilizando explícitamente rezagados (`lateDropped`).
- **Idempotencia *End-to-End* por `EventID` (`seenEventIDs`):** consumidores de brokers *at-least-once* (Kafka, RabbitMQ, SQS) que deduplican reentregas tras caídas de red o rebalanceos para no cobrar ni contabilizar dos veces la misma operación.
- **Gobernanza de consentimiento y derecho de supresión (`ConsentRegistry`, `EraseSubject`):** pipelines analíticos conformes con GDPR/LGPD que bloquean eventos sin consentimiento vigente en la entrada y purgan/revierten las contribuciones individuales de un usuario en vistas agregadas cuando elimina su cuenta.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **El antipatrón *Dual Writes* (*DDIA Cap. 12*):** cuando una aplicación escribe directamente primero en la BD y luego en una caché/índice desde dos llamadas HTTP/TCP separadas, dos peticiones concurrentes pueden llegar en orden `A -> B` a la BD y en orden `B -> A` al índice, dejando ambos almacenes permanentemente inconsistentes. Derivar todo desde un único log CDC ordenado elimina esa carrera.
- **Retención de `seenEventIDs` en producción:** en flujos infinitos no se guarda un `map` ilimitado en RAM, sino claves con TTL mayor que la ventana máxima de reintento o el último offset monótono confirmado por partición.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: agrupar ventanas de negocio usando `time.Now()` al recibir el mensaje en el worker
// (un reinicio de 5 minutos del consumidor apila todos los eventos acumulados en un único minuto falso!).

// INCORRECTO 2: borrar al usuario solo en la tabla primaria `users` olvidando logs CDC, cachés y vistas derivadas.

// CORRECTO: truncar siempre sobre `event.EventTime`, deduplicar por `EventID` y diseñar borrado/minimización de extremo a extremo.
```

### Errores frecuentes
- Confiar solo en transacciones locales o TCP asumiendo que nunca habrá duplicados cuando el cliente reintenta tras un timeout de red (*end-to-end argument*).
- Recolectar telemetría identificable "por si algún día sirve" sin consentimiento ni política de expiración (*data as a liability, DDIA Cap. 14*).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar *Event-Time + Watermarks*:** siempre que midas fenómenos temporales del mundo real o eventos originados fuera del proceso consumidor.
- **Usar *Processing-Time*:** únicamente para métricas internas de salud de la propia máquina consumidora (ej. "mensajes procesados por este pod en el último segundo").

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./08-data-systems/stream-windows-cdc
go test -v -cover ./08-data-systems/stream-windows-cdc
```

Salida esperada:

```text
window-10:00=500
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [Procesamiento batch y stream](../batch-stream/README.md) y [Commit Log Segmentado](../../07-data-models-storage/segmented-commit-log/README.md).
- **Siguiente paso:** [API resiliente (`Idempotency-Key`)](../../13-resilience-scalability/resilient-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 05 — *Designing Data-Intensive Applications***: Cap. 12 (*Change Data Capture, Reasoning About Time: Event time vs processing time, Straggler events*), Cap. 13 (*End-to-End Argument for Databases, Unbundling databases*) y Cap. 14 (*Data Ethics & Governance: privacy, consent, tracking & data deletion*).
