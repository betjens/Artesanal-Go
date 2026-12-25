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

- **Custodia segura de contraseñas frente a robo de base de datos (`PBKDF2` + `subtle.ConstantTimeCompare`):** servicios de identidad que derivan claves lentas con `salt` único por cuenta y verifican hashes en tiempo constante para neutralizar tablas arcoíris, fuerza bruta por GPU y ataques de temporización.
- **APIs sin estado con autorización por roles y protección de borde (`secure-api`):** backends consumidos por SPAs cross-origin y apps móviles que combinan Bearer JWT de vida corta (`HMAC-SHA256` con validación estricta de `alg`), RBAC en contexto tipado (`401` vs `403`), CORS con *preflight* (`Vary: Origin`) y *rate limiting* por IP (`429`).
- **Flujos fuera de banda de un solo uso resistentes a fugas SQL (`token-activation-reset`):** enlaces de verificación de email y restablecimiento de contraseña de 160 bits almacenados únicamente como hash `SHA-256`, aislados por ámbito (`TokenScope`) y purgados tras el primer canje.
- **Defensa en profundidad junto a mTLS/ACLs y anti-CSRF (`10` y `11`):** combinación de identidad criptográfica máquina-a-máquina ([10 — `mtls-acl-authz`](../10-networking-communication/mtls-acl-authz/README.md)) y tokens CSRF para formularios de navegador ([11 — `html-templates-forms-csrf`](../11-web-development/html-templates-forms-csrf/README.md)).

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
