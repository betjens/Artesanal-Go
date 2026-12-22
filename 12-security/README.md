# 12 — Seguridad (`12-security`)

## Objetivo pedagógico

Implementar controles esenciales de seguridad de aplicaciones y APIs usando exclusivamente primitivas criptográficas auditadas de la biblioteca estándar de Go: derivación segura de contraseñas, autenticación por tokens firmados, autorización basada en roles (RBAC), políticas CORS y limitación de tasa (*rate limiting*).

## Conceptos y orden recomendado

| Orden | Concepto | Nivel | Estado |
|---|---|---|---|
| 1 | [API protegida (`secure-api`)](secure-api/README.md) | Profundización | Implementado y probado |
| 2 | [TLS y mTLS](../10-networking-communication/tls/README.md) | Profundización / Avanzado | Implementado en sección `10` |
| 3 | Flujo de activación de usuario y restablecimiento de contraseña con tokens de un solo uso | Profundización | Planificado (Hito 7) |

## Prerrequisitos

- [10 — Redes y comunicación](../10-networking-communication/README.md) y [11 — Desarrollo web](../11-web-development/README.md).

## Casos de uso

- Endpoints de login y emisión de credenciales de corta duración para clientes SPA o móviles.
- Protección de rutas administrativas separando quién es el usuario (**autenticación**) de qué puede hacer (**autorización**) y mitigando fuerza bruta con límites de solicitudes por origen.

## Pensamiento de arquitectura

- **Autenticación vs Autorización:** autenticar verifica identidad (`401 Unauthorized` si falla); autorizar evalúa permisos de una identidad ya autenticada (`403 Forbidden` si no tiene rol suficiente).
- **Comparaciones en tiempo constante:** hashes de contraseña y firmas HMAC deben compararse con `subtle.ConstantTimeCompare` o `hmac.Equal` para evitar ataques de temporización (*timing attacks*).
- **Superficie CSRF vs CORS:** cuando una API autentica exclusivamente mediante cabecera `Authorization: Bearer` (y no cookies enviadas automáticamente por el navegador), no es vulnerable a CSRF clásico, pero debe restringir explícitamente orígenes permitidos en CORS y gestionar solicitudes *preflight* (`OPTIONS`).

## Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -cover ./12-security/...
go run ./12-security/secure-api
```

*(Escucha en `:8082`; requiere `TOKEN_SECRET` de al menos 32 bytes).*

## Dependencias externas y fakes

- **Dependencias externas:** Ninguna (`crypto/pbkdf2`, `crypto/hmac`, `crypto/sha256`, `crypto/subtle`, `crypto/rand`).
- **Alcance y límites:** Las cuentas y contadores de rate limit viven en memoria para demostración local; no sustituyen almacenamiento persistente, gestión de secretos KMS ni auditorías de seguridad de producción.

## Secciones relacionadas y referencias

- Aplicado en: [Authentication Service](../projects/authentication-service/README.md) y [Cloud Native Key-Value Store](../projects/cloud-native-kv/README.md).
- **Bibliografía:** [Libro 08 — *Let's Go*](../references/books.md) (Cap. 9 y 10); [Libro 09 — *Let's Go Further*](../references/books.md) (Cap. 8, 12, 13, 14 y 18); [Libro 03 — *Distributed Services with Go*](../references/books.md) (Cap. 05).
