# API protegida (`secure-api`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Exponer una API requiere capas de defensa complementarias (*defense in depth*). Esta unidad implementa con **cero dependencias externas** cinco controles fundamentales de seguridad backend: **derivación de contraseñas con PBKDF2**, **autenticación con JWT firmado (HMAC-SHA256)**, **autorización por rol (RBAC)**, **control de orígenes cruzados (CORS con preflight)** y **limitación de solicitudes por IP (*rate limiting*)**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Almacenamiento seguro de contraseñas (`newAccount` / `matches`):** genera un `salt` aleatorio de 16 bytes con `crypto/rand`, deriva una clave de 32 bytes con `pbkdf2.Key(sha256.New, ..., 100000, 32)` y compara en tiempo constante con `subtle.ConstantTimeCompare`.
2. **Emisión y verificación estricta de JWT (`signToken` / `verifyToken`):**
   - Firma `header.payload` con `HMAC-SHA256` usando `TOKEN_SECRET` (>= 32 bytes).
   - Al verificar, comprueba estructura de 3 segmentos, integridad criptográfica con `hmac.Equal`, que `alg == "HS256"` y `typ == "JWT"` (previniendo ataques de confusión de algoritmo `alg: "none"`), y expiración `result.Expires > now.Unix()`.
3. **Separación Autenticación vs Autorización:** el middleware `authenticate` valida el token Bearer e inyecta los `claims` en `r.Context()` con una clave tipada privada (`type claimsContextKey struct{}`); el handler `GET /admin` verifica después si `value.Role == "admin"` (`401` vs `403`).
4. **CORS + Preflight y Rate Limiting:** valida `Origin` frente a `allowedOrigin`, añade `Vary: Origin`, responde a `OPTIONS` y aplica un límite por ventana de IP (`429 Too Many Requests`).

## 3. Casos de uso

- **Inicio de sesión resistente a ataques offline y de canal lateral (`PBKDF2` + `ConstantTimeCompare`):** endpoints `/login` de plataformas SaaS que almacenan credenciales con `salt` aleatorio de 128 bits y 100 000 iteraciones SHA-256 sin filtrar tiempos de comparación.
- **Autenticación sin estado para SPAs, móviles y CLIs (`JWT HMAC-SHA256`):** tokens Bearer de corta duración (15 min) con verificación estricta de cabecera (`alg == "HS256"`, `typ == "JWT"`) y firma (`hmac.Equal`) que evitan consultar el almacén de sesiones en cada lectura y bloquean ataques `alg: "none"`.
- **Autorización por roles desacoplada del transporte (`authenticate` + RBAC en `context.Context`):** rutas administrativas (`GET /admin`) donde el middleware inyecta `claims` bajo una clave privada tipada (`claimsContextKey`) y cada handler distingue limpiamente peticiones no autenticadas (`401`) de roles sin permiso (`403`).
- **Exposición controlada cross-origin y freno a fuerza bruta (`CORS` + *Rate Limiting*):** APIs consumidas desde otro dominio (`https://app.ejemplo.com` -> `https://api.ejemplo.com`) que gestionan *preflights* `OPTIONS` con `Vary: Origin` y cortan ráfagas de *credential stuffing* por IP con `429 Too Many Requests`.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **JWT sin estado vs Sesiones opacas ([session-cookie](../../11-web-development/session-cookie/README.md)):** un JWT válido no requiere consultar base de datos en cada petición, pero **no puede revocarse individualmente antes de su expiración** sin añadir una lista de revocación en estado compartido; por ello su tiempo de vida debe ser corto (aquí 15 minutos).
- **CORS no es autenticación:** CORS solo instruye a navegadores honestos sobre qué orígenes pueden leer respuestas; un atacante fuera del navegador ignora CORS por completo.
- **Límite del rate limiter por `r.RemoteAddr`:** si el servidor se despliega detrás de un proxy inverso ([15 — Nginx](../../15-configuration-deployment/README.md)), `RemoteAddr` será la IP del proxy salvo que se extraiga de forma confiable `X-Forwarded-For` únicamente desde proxies autorizados.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: guardar SHA-256 rápido sin salt, comparar hashes con `==`, usar claves string en Context
// o confiar en el campo `alg` del JWT antes de validar que coincide con "HS256".
if string(computedHash) == string(storedHash) {} // Fuga información por tiempo de comparación.

// CORRECTO: PBKDF2 con salt único + ConstantTimeCompare + hmac.Equal + clave privada de context.
type claimsContextKey struct{}
```

### Errores frecuentes
- Devolver `Access-Control-Allow-Origin: *` en rutas que usan credenciales o omitir la cabecera `Vary: Origin` (provocando envenenamiento de cachés intermedias).
- Hardcodear secretos de firma en el código fuente en vez de inyectarlos por entorno y exigir longitud mínima (`len(secret) >= 32`).

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar Bearer JWT corto:** en arquitecturas con múltiples servicios verificadores o clientes no basados en cookies.
- **Evitar:** meter datos sensibles en el payload de un JWT (está codificado en Base64, **firmado pero no cifrado**: cualquiera con el token puede leer sus claims).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./12-security/secure-api
go run ./12-security/secure-api
```

Escucha en `:8082` (cuenta local de demostración: `admin` / `demo`):

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8082/login -ContentType 'application/json' -Body '{"username":"admin","password":"demo"}'
Invoke-RestMethod -Uri http://localhost:8082/admin -Headers @{ Authorization = "Bearer $($login.token)" }
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [TLS y mTLS](../../10-networking-communication/tls/README.md), [Sesiones con cookie HTTP](../../11-web-development/session-cookie/README.md) y [Authentication Service](../../projects/authentication-service/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 09 — *Let's Go Further***: Cap. 8 (*Rate Limiting*), Cap. 13 (*Authentication vs Authorization*), Cap. 14 (*CORS & Preflight requests*) y Cap. 18 (*Authentication with JWT*).
  - **Libro 08 — *Let's Go***: Cap. 10 (*Password encryption*) y Cap. 11 (*Request Context for auth*).
  - **Libro 01 — *Learning Go***: Cap. 14 (*Typed context keys*).
