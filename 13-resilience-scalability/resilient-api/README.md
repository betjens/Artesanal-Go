# API resiliente

Demo de health check e idempotencia, con reintentos, circuit breaker y failover implementados en Go estándar.

Desde la raíz del repositorio:

```powershell
go run ./13-resilience-scalability/resilient-api
```

Escucha en `:8083`. `GET /health` devuelve `{"status":"ok"}`. `POST /payments` exige la cabecera `Idempotency-Key`; repetir la misma clave devuelve la respuesta original sin crear otro pago.

Las pruebas cubren reintentos acotados, apertura del circuit breaker y selección del primer destino disponible. Las claves de idempotencia viven en memoria y se pierden al reiniciar. Para distribuir tráfico entre destinos, consulta [round-robin](../../09-distributed-systems/service-discovery/README.md).
