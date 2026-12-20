# API protegida

Demo HTTP con contraseña derivada mediante PBKDF2, token JWT firmado con HMAC, autorización por rol, CORS y límite de solicitudes. Solo usa la biblioteca estándar.

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go run ./12-security/secure-api
```

Escucha en `:8082`. La cuenta de demostración es `admin` / `demo`; no la uses fuera de local. `POST /login` emite un token de 15 minutos. `GET /admin` requiere un Bearer token con rol `admin`. `GET /health` comprueba disponibilidad. El origen permitido por CORS es `http://localhost:3000`.

La contraseña se deriva con PBKDF2-HMAC-SHA256 y un salt aleatorio al iniciar. El token usa una firma HMAC-SHA256 y una expiración. El secreto de firma viene de `TOKEN_SECRET` en `.env`; cambia el valor local antes de usarlo en un entorno real. TLS se demuestra aparte en [TLS y mTLS](../../10-networking-communication/tls/README.md).

Prueba manual:

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8082/login -ContentType 'application/json' -Body '{"username":"admin","password":"demo"}'
Invoke-RestMethod -Uri http://localhost:8082/admin -Headers @{ Authorization = "Bearer $($login.token)" }
```
