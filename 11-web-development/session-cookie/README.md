# Sesiones con cookie HTTP

Ejemplo pequeño de creación, consulta y eliminación de una sesión mediante cookie.

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./11-web-development/session-cookie
```

El servidor escucha en `:8081`. `POST /session` acepta `{"user":"nombre"}`, `GET /session` devuelve esa identidad y `DELETE /session` invalida la sesión. La creación simula que la identidad ya fue autenticada: este ejemplo no implementa inicio de sesión ni valida credenciales.

La cookie usa `HttpOnly`, `SameSite=Lax` y expira a los 30 minutos. Las sesiones solo viven en memoria y se pierden al reiniciar. En local, `COOKIE_SECURE=false`; actívalo en `true` cuando el servidor se use detrás de HTTPS.
