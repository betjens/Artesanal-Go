# Authentication Service

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## Alcance

Servicio de autenticación con registro, **activación de cuenta mediante token de un solo uso hasheado con SHA-256**, outbox fake verificable en memoria, login, sesiones opacas revocables y endpoint de identidad. Usa `crypto/pbkdf2`, `crypto/sha256` y `crypto/rand` de la biblioteca estándar sin dependencias externas.

## Arquitectura

El handler HTTP en [api.go](api.go) valida solicitudes JSON estrictas y delega el estado a `authStore` en [auth.go](auth.go). Las contraseñas se almacenan como salt aleatorio más derivación `PBKDF2-HMAC-SHA256`. Al registrar una cuenta, se emite un token aleatorio de 256 bits con caducidad de 24 horas: el texto plano se entrega en la respuesta local y en el `outbox` fake para pruebas deterministas, mientras que `authStore` almacena **únicamente su hash `[32]byte` SHA-256**. Cada sesión autenticada recibe un token opaco independiente que expira a los 30 minutos.

```text
POST /users       -> hash PBKDF2 + hash SHA-256 de activacion (24h) + outbox fake
POST /activations -> verifica SHA-256, marca activated=true y quema el token
POST /sessions    -> token de sesion opaco aleatorio (30m)
GET /me           -> {"username":"...", "activated":true/false}
DELETE /sessions  -> revocacion inmediata
```

## Decisiones

- **Separación criptográfica entre contraseñas y tokens:** las contraseñas humanas (baja entropía) usan `PBKDF2` con 100 000 iteraciones y salt por usuario; los tokens de activación generados con 32 bytes de `crypto/rand` tienen entropía uniforme suficiente para indexarse directamente por `sha256.Sum256` (`[32]byte`) sin almacenar nunca el secreto en claro en la tabla de activaciones.
- **Un solo uso y reloj inyectable (`store.now`):** `POST /activations` elimina el hash inmediatamente al consultarlo; un segundo uso o un token vencido (> 24 h) responde `401 Unauthorized`. El reloj inyectable permite probar expiraciones de sesiones y activaciones sin `time.Sleep`.
- **Compatibilidad del flujo de sesión:** un usuario recién registrado puede iniciar sesión y consultar `GET /me`, donde verá `"activated": false` hasta completar `POST /activations`.

## Casos de uso

- **Registro SaaS con verificación obligatoria de correo (`POST /users` → `POST /activations`):** emisión de enlaces de activación de un solo uso almacenando exclusivamente su digest `SHA-256` en base de datos para que una filtración de lectura no comprometa cuentas pendientes.
- **Almacenamiento seguro de credenciales humanas (`PBKDF2-HMAC-SHA256`):** protección frente a ataques de diccionario y tablas arcoíris mediante salt criptográfico único por usuario y factor de trabajo alto.
- **Sesiones opacas con revocación instantánea (`DELETE /sessions`):** cierre inmediato de sesión en aplicaciones financieras o paneles internos donde esperar a que expire un JWT sin estado no es aceptable.

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/authentication-service
```

Escucha en `:8087` (configurable con `AUTH_ADDR`) con `ReadHeaderTimeout: 5s`. Prueba manual:

```powershell
$reg = Invoke-RestMethod -Method Post -Uri http://localhost:8087/users -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
$session = Invoke-RestMethod -Method Post -Uri http://localhost:8087/sessions -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
Invoke-RestMethod -Uri http://localhost:8087/me -Headers @{ Authorization = "Bearer $($session.token)" }
Invoke-RestMethod -Method Post -Uri http://localhost:8087/activations -ContentType 'application/json' -Body (@{ token = $reg.activation_token } | ConvertTo-Json)
Invoke-RestMethod -Uri http://localhost:8087/me -Headers @{ Authorization = "Bearer $($session.token)" }
```

## Pruebas

```powershell
go test -v -cover ./projects/authentication-service
```

Las pruebas verifican registro duplicado, credenciales inválidas, emisión en `outbox` e indexación por hash SHA-256, activación de cuenta, rechazo de reutilización del token, expiración determinista a las 24 h y expiración/revocación de sesiones.

## Límites

Usuarios, activaciones, `outbox` y sesiones viven en memoria y se pierden al reiniciar. En un sistema de producción, `POST /users` no devolvería `activation_token` en el cuerpo HTTP, sino que lo enviaría exclusivamente fuera de banda mediante un adaptador de correo real; aquí se expone junto al `outbox` en memoria como simulación local verificable sin SMTP externo. Tampoco incluye recuperación de contraseña, MFA, limitación de tasa por IP ni TLS.

## Conceptos relacionados y bibliografía

- [Activación de cuenta y tokens hasheados](../../12-security/token-activation-reset/README.md)
- [API protegida con token firmado](../../12-security/secure-api/README.md)
- [Sesiones con cookie HTTP](../../11-web-development/session-cookie/README.md)
- [Cloud Native Key-Value Store](../cloud-native-kv/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 08 (*Let's Go*, Cap. 10) y Libro 09 (*Let's Go Further*, Cap. 10, 12, 13 y 14).
