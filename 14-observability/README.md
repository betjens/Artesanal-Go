# 14 — Observabilidad (`14-observability`)

## Objetivo pedagógico

Instrumentar servicios HTTP en Go estándar para comprender su estado interno desde sus salidas externas: registros estructurados en JSON (`log/slog`), propagación de identificadores de correlación (`X-Trace-ID`), contadores atómicos de métricas HTTP, metadatos de versión compilada y sondas de salud.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Servicio observable (`observable-api`)](observable-api/README.md) | Profundización | Implementado y probado |
| 2 | Métricas con `expvar` y recolector fake local de spans de trazas | Profundización / Avanzado | Planificado (Hito 7) |

## Prerrequisitos

- [11 — Desarrollo web](../11-web-development/README.md) y [04 — Concurrencia](../04-concurrency/README.md).

## Casos de uso

- APIs en producción que requieren correlacionar líneas de log por solicitud, alertar sobre tasas de error (`status >= 400`) y confirmar qué versión exacta del binario está desplegada.
- Activación controlada de capacidades mediante *feature flags* configurables sin recompilar.

## Pensamiento de arquitectura

Los tres pilares de la observabilidad cumplen funciones complementarias:
- **Métricas:** indican *qué* está fallando o degradándose con coste constante en memoria (contadores agregados, tasas de error).
- **Logs estructurados:** registran el contexto discreto de cada evento en formato procesable por máquina (`log/slog`).
- **Trazas / Correlación:** conectan el recorrido de una petición entre componentes. En `observable-api`, `X-Trace-ID` correlaciona logs y cabeceras sin requerir un collector OpenTelemetry externo (distinguiendo claramente correlación de logs frente a trazado distribuido completo con árbol de spans).

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -cover ./14-observability/...
go run ./14-observability/observable-api
```

*(Escucha en `OBSERVABILITY_ADDR`, por defecto `:8084`).*

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`log/slog`, `sync/atomic`, `net/http`). No exige Prometheus ni un collector OpenTelemetry externo para ejecutar ni verificar la instrumentación.

## Secciones relacionadas y referencias

- Desplegado y verificado en: [15 — Configuración y despliegue](../15-configuration-deployment/README.md) y aplicado en [Cloud Native KV](../projects/cloud-native-kv/README.md).
- **Bibliografía:** [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 10 y 11); [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 06); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 05); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 7, 15 y 16).
