# 14 — Observabilidad (`14-observability`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Instrumentar los tres pilares de la observabilidad en servicios Go estándar sin exigir colectores externos para aprender ni verificar su comportamiento: **logs estructurados JSON (`log/slog`)**, **métricas HTTP tanto en formato Prometheus texto como con `expvar`**, y **trazado distribuido con propagación W3C `traceparent` y árbol jerárquico de *spans* padre-hijo**.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [Servicio observable: `slog` JSON, `/metrics`, `/version` y Feature Flags (`observable-api`)](observable-api/README.md) | Profundización | Implementado y probado |
| 2 | [Métricas `expvar` y Trazado W3C con Collector Fake (`tracing-expvar`)](tracing-expvar/README.md) | Profundización / Avanzado | Implementado y probado |

## Prerrequisitos

- [11 — Desarrollo web](../11-web-development/README.md) y [04 — Concurrencia](../04-concurrency/README.md).

## Casos de uso

- Diagnóstico de errores, latencias por etapa interna (HTTP -> repositorio -> cliente externo) y confirmación de versión compilada (`-ldflags`).
- Exposición de contadores de negocio y estado del runtime (`NumGoroutine`) sin estado global mutable que contamine pruebas paralelas.

## Pensamiento de arquitectura

- **Correlación vs Trazado:** un ID plano en logs responde *qué mensajes pertenecen a la misma solicitud*; un árbol de *spans* padre-hijo con `traceparent` responde *dónde se consumió el tiempo dentro de esa solicitud y a través de varios servicios*.
- **Encapsulación:** tanto los contadores atómicos como las variables `expvar` se instancian por handler/servidor en vez de globales de paquete, manteniendo los tests herméticos y paralelizables.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./14-observability/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`log/slog`, `expvar`, `sync/atomic`, `net/http`).
- **Fake incluido:** `FakeTraceCollector` en `tracing-expvar` recolecta spans padre-hijo en memoria verificando el estándar W3C `traceparent` sin necesidad de OpenTelemetry Collector o Jaeger.

## Secciones relacionadas y referencias

- Desplegado y verificado en: [15 — Configuración y despliegue](../15-configuration-deployment/README.md) y aplicado en [Cloud Native KV](../projects/cloud-native-kv/README.md).
- **Bibliografía:** [Libro 07 — *Cloud Native Go*](../references/books.md) (Cap. 10 y 11); [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 06); [Libro 04 — *Efficient Go*](../references/books.md) (Cap. 05); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 7, 15 y 16).
