# 12 — Seguridad (`12-security`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Objetivo pedagógico

Implementar controles criptográficos y de acceso backend usando exclusivamente paquetes auditados de la biblioteca estándar de Go: derivación lenta de contraseñas con PBKDF2, emisión y validación estricta de JWT HMAC, autorización por roles (RBAC), políticas CORS con *preflight*, limitación de tasa por IP y **flujos de activación/recuperación de cuenta mediante tokens de un solo uso almacenados como hash SHA-256**.

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [API protegida: PBKDF2, JWT, RBAC, CORS y Rate Limit (`secure-api`)](secure-api/README.md) | Profundización | Implementado y probado |
| 2 | [Activación y Reset con Tokens Hasheados (`token-activation-reset`)](token-activation-reset/README.md) | Profundización | Implementado y probado |
| 3 | [TLS, mTLS y Autorización ACL](../10-networking-communication/mtls-acl-authz/README.md) | Avanzado | Implementado en sección `10` |
| 4 | [Protección CSRF en formularios HTML](../11-web-development/html-templates-forms-csrf/README.md) | Profundización | Implementado en sección `11` |

## Prerrequisitos

- [10 — Redes y comunicación](../10-networking-communication/README.md) y [11 — Desarrollo web](../11-web-development/README.md).

## Casos de uso

- Protección de APIs REST consumidas por SPAs y clientes móviles.
- Verificación de correo electrónico y restablecimiento de contraseñas resistentes a filtraciones de lectura de la base de datos.

## Pensamiento de arquitectura

- **Algoritmo adecuado según entropía:** contraseñas humanas (baja entropía) exigen KDF lento con salt (`PBKDF2`); tokens aleatorios de 160+ bits generados con `crypto/rand` (alta entropía) se almacenan como hash `SHA-256` rápido y con aislamiento estricto de propósito (`TokenScope`).
- **Comparaciones en tiempo constante:** usa siempre `subtle.ConstantTimeCompare` o `hmac.Equal` al verificar credenciales, firmas o tokens CSRF.

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./12-security/...
```

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`crypto/pbkdf2`, `crypto/hmac`, `crypto/sha256`, `crypto/subtle`, `crypto/rand`).
- **Fakes utilizados:** `outbox` en memoria con reloj inyectable (`now func() time.Time`) en `token-activation-reset` para probar envío y caducidad de tokens sin servidor SMTP ni sleeps.

## Secciones relacionadas y referencias

- Aplicado en: [Authentication Service](../projects/authentication-service/README.md) y [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md).
- **Bibliografía:** [Libro 08 — *Let's Go*](../references/books.md) (Cap. 9 y 10); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 8, 12, 13, 14 y 18); [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 05).
