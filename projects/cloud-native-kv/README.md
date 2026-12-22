# Cloud Native Key-Value Store

## Requisitos

Go 1.27. No requiere paquetes externos.

## Arquitectura

Una API HTTP protege las rutas de datos con una clave Bearer. El almacenamiento asigna cada clave a una de ocho particiones usando FNV-1a. Cada escritura actualiza un mapa primario y una réplica local bajo el mismo mutex de partición.

```text
Cliente --Bearer--> API HTTP --> particion(key) --> primario
                                               \-> replica local
```

El proyecto combina [particionado y replicación](../../08-data-systems/partition-replication/README.md), [API HTTP y JSON](../../10-networking-communication/http-json/README.md), controles de [seguridad](../../12-security/README.md), y health/metrics con [observabilidad](../../14-observability/README.md).

## Decisiones

- Particiones independientes reducen la contención entre claves distintas.
- Se escribe en ambas copias antes de responder, para que una lectura pueda usar la réplica local.
- La clave de API se compara en tiempo constante y se configura por entorno.
- Health y métricas son públicos; las rutas de datos requieren autenticación.

## Ejecución

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./projects/cloud-native-kv
```

Escucha en `KV_ADDR` (por defecto `:8085`). `KV_API_KEY` debe tener al menos 32 caracteres.

```powershell
$headers = @{ Authorization = 'Bearer artesanal-go-demo-api-key-change-me-123456789' }
Invoke-RestMethod -Method Put -Uri http://localhost:8085/kv/greeting -Headers $headers -ContentType 'application/json' -Body '{"value":"hola"}'
Invoke-RestMethod -Uri http://localhost:8085/kv/greeting -Headers $headers
curl.exe -X DELETE http://localhost:8085/kv/greeting -H "Authorization: Bearer artesanal-go-demo-api-key-change-me-123456789"
```

`GET /healthz` responde `{"status":"ok"}` y `GET /metrics` expone contadores Prometheus de solicitudes y errores.

## Pruebas

```powershell
go test ./projects/cloud-native-kv
```

Las pruebas verifican partición estable, copia local, lectura desde réplica, CRUD HTTP y autorización.

## Contenedor y Kubernetes

Estos manifiestos son ejemplos opcionales; el core se ejecuta y se prueba directamente con Go, sin Docker ni Kubernetes.

El [Dockerfile](Dockerfile) compila un binario estático y lo ejecuta sin privilegios:

```powershell
docker build -f projects/cloud-native-kv/Dockerfile -t artesanal-go/cloud-native-kv:local .
docker run --rm -p 8085:8085 -e KV_API_KEY='artesanal-go-demo-api-key-change-me-123456789' artesanal-go/cloud-native-kv:local
```

El [manifiesto](kubernetes.yaml) define Deployment, Service, ConfigMap y probes. Antes de aplicarlo crea el secreto de API en el clúster:

```powershell
kubectl create secret generic cloud-native-kv --from-literal=KV_API_KEY='artesanal-go-demo-api-key-change-me-123456789'
kubectl apply -f projects/cloud-native-kv/kubernetes.yaml
```

Carga la imagen `artesanal-go/cloud-native-kv:local` en el clúster local antes de aplicar el manifiesto.

Para verificar localmente el Dockerfile, el contrato del manifiesto, el health check y el CRUD sin esos recursos:

```powershell
go test ./projects/cloud-native-kv -run TestFakeDeploymentAndCRUD
```

## Límites

La réplica y las particiones viven en un único proceso. No hay persistencia a disco, replicación de red, consenso, cifrado de transporte ni rotación de claves. No ofrece tolerancia a la pérdida del proceso; es una composición educativa de los conceptos enlazados.

## Referencias

- [Catálogo bibliográfico](../../references/books.md): Libro 07 (*Cloud Native Go*, Cap. 5–11) y Libro 05 (*Designing Data-Intensive Applications*, Cap. 06 y 07)
- [Particionado y replicación](../../08-data-systems/partition-replication/README.md)
- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)
- [Configuración y despliegue con fakes](../../15-configuration-deployment/README.md)
