# Cloud Native Key-Value Store

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Requisitos

Go 1.27. No requiere paquetes externos (100 % biblioteca estándar).

## Arquitectura

Una API HTTP protege las rutas de datos con una clave Bearer. El almacenamiento en [store.go](store.go) asigna cada clave a una de ocho particiones usando FNV-1a. Cada escritura actualiza un mapa primario y una réplica local bajo el mismo mutex de partición.

De forma opcional, cuando se configura `KV_WAL_PATH` (o se construye el almacén con `newStoreWithWAL`), [wal.go](wal.go) mantiene un **Transaction Log / Write-Ahead Log (WAL) append-only** en formato JSON Lines (`.jsonl`) para operaciones `put` y `delete`. Al iniciar el servicio, reproduce secuencialmente el archivo para reconstruir tanto `primary` como `replica`, y persiste cada mutación nueva con `file.Sync()` antes de aplicarla en memoria y responder al cliente. Si `KV_WAL_PATH` está vacío, el almacén funciona 100 % en memoria.

```text
Cliente --Bearer--> API HTTP --> particion(key) --> WAL JSONL opcional (fsync)
                                               \-> primario + replica local
```

El proyecto combina [log append-only](../../07-data-models-storage/append-log/README.md), [particionado y replicación](../../08-data-systems/partition-replication/README.md), [API HTTP y JSON](../../10-networking-communication/http-json/README.md), controles de [seguridad](../../12-security/README.md) y health/metrics con [observabilidad](../../14-observability/README.md).

## Decisiones

- **Particiones independientes:** reducen la contención entre claves distintas mientras serializan el orden de escritura en memoria y en el WAL para una misma partición.
- **Write-Ahead Log antes de confirmar:** si falla la escritura o `Sync()` del archivo WAL, la operación aborta con error sin desincronizar los mapas en memoria.
- **Doble copia local:** se escribe en `primary` y `replica` (tanto en vivo como al reproducir el WAL) para demostrar lectura de respaldo ante pérdida de la copia primaria en memoria.
- **Seguridad y operación:** la clave de API se compara en tiempo constante (`subtle.ConstantTimeCompare`), el servidor fija `ReadHeaderTimeout: 5s` y expone `/healthz` y `/metrics` públicos.

## Casos de uso

- **Almacén de flags y configuración de baja latencia:** particionado por hash FNV-1a en memoria para absorber lecturas/escrituras concurrentes de alta frecuencia sin bloquear un único mutex global.
- **Persistencia ligera en nodos *edge* o *sidecars* (`KV_WAL_PATH`):** reconstrucción exacta del estado en memoria tras reinicios del contenedor reproduciendo el *Write-Ahead Log* JSONL sincronizado con `fsync`.
- **Servicios internos protegidos máquina a máquina:** autenticación Bearer en tiempo constante combinada con `/healthz` y `/metrics` listos para sondas de Kubernetes.

## Ejecución

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./projects/cloud-native-kv
```

Escucha en `KV_ADDR` (por defecto `:8085`). `KV_API_KEY` debe tener al menos 32 caracteres. Para activar persistencia local basada en WAL, define `KV_WAL_PATH` (por ejemplo `KV_WAL_PATH=./tmp/kv.wal.jsonl`).

```powershell
$headers = @{ Authorization = 'Bearer artesanal-go-demo-api-key-change-me-123456789' }
Invoke-RestMethod -Method Put -Uri http://localhost:8085/kv/greeting -Headers $headers -ContentType 'application/json' -Body '{"value":"hola"}'
Invoke-RestMethod -Uri http://localhost:8085/kv/greeting -Headers $headers
curl.exe -X DELETE http://localhost:8085/kv/greeting -H "Authorization: Bearer artesanal-go-demo-api-key-change-me-123456789"
```

`GET /healthz` responde `{"status":"ok"}` y `GET /metrics` expone contadores Prometheus de solicitudes y errores.

## Pruebas

```powershell
go test -v -cover ./projects/cloud-native-kv
```

Las pruebas verifican partición estable, lectura desde réplica, escritura/cierre/reapertura desde WAL JSONL con reproducción de `delete` sobre `t.TempDir()`, rechazo de WAL corrupto, CRUD HTTP y autorización.

## Contenedor y Kubernetes

Estos manifiestos son ejemplos opcionales; el núcleo se ejecuta y se prueba directamente con Go, sin Docker ni Kubernetes.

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

La réplica y las particiones viven en un único proceso. Aunque el WAL opcional en disco permite recuperar el estado tras reiniciar el proceso, no implementa compactación de log (*snapshots* / rotación de segmentos), checksums CRC por registro frente a cortes eléctricos a mitad de línea, replicación por red, consenso distribuido ni TLS.

## Referencias

- [Catálogo bibliográfico](../../references/books.md): Libro 07 (*Cloud Native Go*, Cap. 5–11), Libro 03 (*Distributed Services with Go*, Cap. 03) y Libro 05 (*Designing Data-Intensive Applications*, Cap. 03, 06 y 07)
- [Log JSON append-only](../../07-data-models-storage/append-log/README.md)
- [Particionado y replicación](../../08-data-systems/partition-replication/README.md)
- [API HTTP y JSON](../../10-networking-communication/http-json/README.md)
- [Configuración y despliegue con fakes](../../15-configuration-deployment/README.md)
