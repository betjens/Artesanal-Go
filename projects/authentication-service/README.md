# Authentication Service

## Alcance

Servicio pequeño de autenticación con registro, login, sesiones opacas revocables y endpoint de identidad. Usa PBKDF2 de la biblioteca estándar y no requiere dependencias externas.

## Arquitectura

El handler HTTP valida solicitudes y delega usuarios/sesiones a un store concurrente en memoria. Las contraseñas se guardan como salt aleatorio más derivación PBKDF2-HMAC-SHA256. Cada sesión recibe un token aleatorio de 256 bits y expira a los 30 minutos.

```text
POST /users -> hash de contraseña
POST /sessions -> token opaco aleatorio
GET /me -> validación de sesión
DELETE /sessions -> revocación
```

## Ejecución

Desde la raíz del repositorio:

```powershell
go run ./projects/authentication-service
```

Escucha en `:8087`. Prueba manual:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8087/users -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
$session = Invoke-RestMethod -Method Post -Uri http://localhost:8087/sessions -ContentType 'application/json' -Body '{"username":"ana","password":"correct-horse-42"}'
Invoke-RestMethod -Uri http://localhost:8087/me -Headers @{ Authorization = "Bearer $($session.token)" }
```

## Pruebas

```powershell
go test ./projects/authentication-service
```

Las pruebas cubren registro duplicado, credenciales incorrectas, acceso autenticado y revocación.

## Límites

Usuarios y sesiones viven en memoria y se pierden al reiniciar. Este ejemplo no incluye persistencia, recuperación de cuenta, roles, rotación de claves ni almacenamiento distribuido. Para producción, la política de contraseñas y almacenamiento debe ajustarse al sistema real.

## Conceptos relacionados y bibliografía

- [API protegida con token firmado](../../12-security/secure-api/README.md)
- [Sesiones con cookie HTTP](../../11-web-development/session-cookie/README.md)
- [Cloud Native Key-Value Store](../cloud-native-kv/README.md)
- **Libros de referencia ([catálogo](../../references/books.md)):** Libro 08 (*Let's Go*, Cap. 10) y Libro 09 (*Let's Go Further*, Cap. 10, 12 y 13).
