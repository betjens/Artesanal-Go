# Autorización ACL sobre identidad mTLS (`mtls-acl-authz`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

En [tls](../tls/README.md) verificamos criptográficamente que tanto cliente como servidor poseen certificados firmados por la misma CA (**autenticación mutua**). Sin embargo, en un clúster con 30 microservicios autenticados por la misma CA interna, permitir que cualquier certificado válido ejecute cualquier operación violaría el **principio de mínimo privilegio**. Siguiendo **Libro 03 (*Distributed Services with Go*, Cap. 05)**, el servidor extrae la identidad verificada del certificado X.509 del par y consulta una **Lista de Control de Acceso (*ACL*)** por acción (`log:produce` vs `log:consume`).

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y [main_test.go](main_test.go):
1. **Identidad anclada al handshake TLS (`VerifiedPeerCommonName`):**
   - Cuando `tls.Config` exige `tls.RequireAndVerifyClientCert`, `r.TLS.PeerCertificates[0]` contiene el certificado hoja del cliente **ya validado contra `ClientCAs`**.
   - Nunca se lee la identidad de una cabecera HTTP falsificable (`X-Client-Name`), sino directamente de `PeerCertificates[0].Subject.CommonName` (o URI SPIFFE en `SubjectAltName`).
2. **Política *Deny-by-Default* (`ACLAuthorizer`):**
   - Cualquier identidad o acción no registrada explícitamente con `Grant` devuelve `false` (`403 Forbidden`).
   - En la prueba, tanto `writer-svc` como `reader-svc` superan el handshake mTLS con éxito, pero al intentar `POST /records`, `writer-svc` recibe `201 Created` mientras `reader-svc` recibe `403 Forbidden`.

## 3. Casos de uso

- **Separación estricta entre productores y consumidores en brokers/logs distribuidos (`log:produce` vs `log:consume`):** clústeres de eventos o registros de auditoría donde tanto `writer-svc` como `reader-svc` están autenticados por la misma CA interna, pero la ACL bloquea con `403 Forbidden` cualquier intento de escritura desde un lector.
- **Identidad *Zero Trust* anclada al certificado X.509 (`PeerCertificates[0]`):** arquitecturas *service mesh* (estilo SPIFFE/Istio) que extraen la identidad verificada del handshake TLS en vez de cabeceras HTTP falsificables (`X-Service-Identity`) para aplicar políticas *deny-by-default*.
- **Trazabilidad forense separando autenticación (`401`/alerta TLS) de autorización (`403`):** APIs internas financieras o multi-inquilino con un certificado único por microservicio que permiten registrar exactamente qué servicio intentó ejecutar una operación fuera de su alcance.

## 4. Pensamiento arquitectónico y trade-offs

- **Autenticación (`401` / rechazo TLS) vs Autorización (`403`):** mantener ambos conceptos separados permite auditar exactamente *qué* servicio intentó realizar una acción no autorizada sin compartir claves simétricas entre servicios.
- **ACL estática vs RBAC/ABAC:** una tabla ACL directa `(principal, action)` es ideal para pocos servicios internos bien conocidos; cuando hay cientos de identidades dinámicas, agrupar permisos en roles (RBAC) reduce la carga administrativa.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: asumir que "superó mTLS con nuestra CA interna" equivale a permiso total de administrador.
// INCORRECTO 2: confiar en `r.Header.Get("X-Service-Identity")` en vez de `r.TLS.PeerCertificates[0]`.

// CORRECTO: extraer identidad del certificado X.509 verificado por TLS y evaluar ACL deny-by-default.
```

### Errores frecuentes
- Usar `tls.VerifyClientCertIfGiven` olvidando rechazar peticiones anónimas cuando `len(r.TLS.PeerCertificates) == 0`.
- Compartir el mismo certificado `client.pem` entre todos los microservicios del clúster, anulando tanto la trazabilidad de auditoría como la granularidad de la ACL.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en toda API o servicio RPC interno multi-inquilino o con separación entre escritores y lectores.
- **Evitar:** codificar reglas ACL en `if cn == "svc-a"` dispersos por el código; centralízalas en un autorizador declarativo y testeable.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./10-networking-communication/mtls-acl-authz
go test -v -cover ./10-networking-communication/mtls-acl-authz
```

Salida esperada de `go run`:

```text
writer-produce=true reader-produce=false reader-consume=true
```

## 8. Relacionado y referencias bibliográficas

- **Prerrequisito:** [TLS y mTLS](../tls/README.md).
- **Relacionado con:** [API protegida con RBAC JWT](../../12-security/secure-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 05 (*Security & Access Control: Authentication vs Authorization, Access Control Lists over mTLS*).
