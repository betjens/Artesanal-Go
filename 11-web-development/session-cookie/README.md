# Sesiones con cookie HTTP (`session-cookie`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

HTTP es un protocolo sin estado (*stateless*): cada petición es independiente de la anterior. Para recordar la identidad de un usuario entre solicitudes en aplicaciones orientadas a navegador sin confiar datos mutables al cliente, el servidor genera un **identificador de sesión opaco y criptográficamente aleatorio**, guarda el estado asociado en servidor y entrega al cliente únicamente ese identificador dentro de una **cookie HTTP endurecida**.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
- **Entropía criptográfica (`crypto/rand`):** `store.create` genera 32 bytes (256 bits) aleatorios codificados en Base64 URL-safe, haciendo inviable adivinar o enumerar sesiones activas.
- **Atributos de seguridad de la cookie (`artesanal_session`):**
  - `HttpOnly: true`: impide que scripts JavaScript (`document.cookie`) lean el token ante un eventual fallo XSS.
  - `SameSite: http.SameSiteLaxMode`: mitiga el envío automático de la cookie en peticiones cruzadas de terceros.
  - `Secure: store.secure`: controlado por `COOKIE_SECURE` (`false` solo en `http://localhost`; obligatorio `true` bajo HTTPS en producción).
  - `Expires`: caducidad explícita de 30 minutos verificada y purgada perezosamente en el servidor (`store.get`).
- **Invalidación doble (`store.delete`):** borra la entrada del mapa en servidor **y** envía `MaxAge: -1` para ordenar al navegador descartar la cookie.

## 3. Casos de uso

- **Autenticación con estado en aplicaciones web del mismo dominio (`crypto/rand` 256 bits):** portales bancarios, paneles SaaS y back-offices donde el navegador solo recibe un identificador opaco imposible de enumerar mientras los permisos y metadatos residen seguros en el servidor.
- **Mitigación de robo de sesión en navegadores (`HttpOnly` + `SameSite=Lax` + `Secure`):** protección frente a lectura del identificador desde scripts inyectados (`document.cookie`), envío cruzado accidental en terceros y exposición en texto plano cuando se fuerza HTTPS en producción (`COOKIE_SECURE=true`).
- **Revocación inmediata e invalidación doble (`DELETE /session` + `MaxAge: -1`):** cierre forzoso de sesiones activas al cambiar contraseña, revocar un empleado o cerrar sesión, purgando el estado en servidor y ordenando al navegador borrar la cookie simultáneamente.

## 4. Pensamiento arquitectónico, límites y trade-offs

- **Sesiones opacas en servidor vs Tokens firmados sin estado (JWT en [secure-api](../../12-security/secure-api/README.md)):**
  - Las sesiones opacas permiten **revocación inmediata** (`DELETE /session`) sin listas negras complejas, pero requieren almacenamiento compartido o afinidad si hay múltiples réplicas del servidor.
  - Las cookies enviadas automáticamente por el navegador requieren estrategia anti-**CSRF** (`SameSite`, verificación de origen o tokens CSRF) en operaciones que mutan estado.
- **Alcance del ejemplo:** `POST /session` aisla exclusivamente el mecanismo de transporte y ciclo de vida de la cookie asumiendo identidad ya verificada; la validación completa de credenciales con PBKDF2 se integra en [Authentication Service](../../projects/authentication-service/README.md).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: generar IDs de sesión con math/rand o secuenciales, sin HttpOnly y sin borrar del servidor al cerrar.
tokenBad := strconv.Itoa(nextID) // Predecible: permite secuestro trivial de sesiones ajenas (Session Hijacking).

// CORRECTO: 256 bits con crypto/rand + HttpOnly + SameSite + verificación de expiración en servidor.
var tokenBytes [32]byte
_, err := rand.Read(tokenBytes[:])
```

### Errores frecuentes
- Confiar en que el navegador dejará de enviar una cookie expirada sin comprobar `time.Now().After(session.expiresAt)` en el servidor (un atacante con `curl` puede enviar cualquier cookie cuando quiera).
- Desplegar en HTTPS olvidando activar `Secure: true`, exponiendo la cookie si el cliente realiza una petición `http://` accidental.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en aplicaciones web consumidas desde navegadores del mismo dominio donde la revocación inmediata y `HttpOnly` son prioritarias.
- **Evitarlo:** en clientes CLI, SDKs o integraciones máquina-a-máquina, donde los tokens `Authorization: Bearer` son más limpios y explícitos.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
Copy-Item .env.example .env
go test -v -cover ./11-web-development/session-cookie
go run ./11-web-development/session-cookie
```

Escucha en `:8081` (`POST /session` con `{"user":"ana"}`, `GET /session` y `DELETE /session`).

## 8. Relacionado y referencias bibliográficas

- **Comparar con:** [API protegida con JWT Bearer](../../12-security/secure-api/README.md) y [Authentication Service](../../projects/authentication-service/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 08 — *Let's Go***: Cap. 8 (*Sessions & Stateful HTTP*) y Cap. 10 (*Authentication, Logout & session security*).
