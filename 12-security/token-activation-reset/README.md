# Activación de cuenta y Reset de contraseña con Tokens Hasheados (`token-activation-reset`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Los flujos de verificación de correo electrónico y recuperación de contraseña emiten credenciales temporales de alto privilegio. Si una aplicación guarda esos tokens en texto plano en la tabla `tokens`, cualquier filtración de lectura SQL (backup expuesto, inyección SQL en otra tabla) permite a un atacante tomar control inmediato de cuentas ajenas. Siguiendo **Libro 09 (*Let's Go Further*, Cap. 12 y 18)**, el servidor genera un token aleatorio de alta entropía, **envía el texto plano solo al usuario (vía adaptador de correo) y persiste únicamente su hash `SHA-256`** ligado a un propósito (`scope`) y caducidad estrictos.

## 2. Modelo mental y cómo funciona

En [main.go](main.go):
1. **Generación de alta entropía (`IssueToken`):** lee 20 bytes (160 bits) de `crypto/rand` y los codifica en `Base32` sin padding (fácil de copiar/pegar en enlaces de correo sin caracteres ambiguos de URL).
2. **¿Por qué `SHA-256` rápido aquí y `PBKDF2` lento en contraseñas?**
   - Las contraseñas elegidas por humanos tienen **baja entropía** y son vulnerables a diccionarios/fuerza bruta GPU: exigen algoritmos lentos con salt (`PBKDF2`, `Argon2`, `bcrypt`).
   - Un token generado con 160 bits de `crypto/rand` tiene $2^{160}$ combinaciones uniformes (**imposible de atacar por fuerza bruta**): un único `SHA-256` rápido protege completamente el secreto almacenado sin gastar 100 ms de CPU en cada petición autenticada.
3. **Separación por `TokenScope` y consumo de un solo uso (`consumeLocked`):**
   - Cada registro ata `(hash, userID, scope, expiresAt)`. Un token emitido con `ScopeActivation` falla con `ErrInvalidOrExpiredToken` si alguien intenta presentarlo en `ResetPassword`.
   - En cuanto se consume válidamente, se eliminan todos los tokens pendientes de ese `(userID, scope)`, garantizando semántica estricta de **un solo uso**.

## 3. Casos de uso

- **Enlaces de recuperación y *magic links* inmunes a volcados SQL (`crypto/rand` 160 bits + `SHA-256`):** tablas `tokens` donde persistir solo el hash SHA-256 impide que un atacante con acceso de solo lectura a backups o réplicas SQL tome control de cuentas con tokens pendientes.
- **Aislamiento estricto por ámbito de seguridad (`TokenScope`):** sistemas de identidad que emiten tokens para verificación de registro (`ScopeActivation`), cambio de contraseña (`ScopePasswordReset`) o confirmación de email, impidiendo que un enlace de bienvenida pueda canjearse en el endpoint de reset de contraseña.
- **Invalidación atómica de un solo uso y pruebas sin SMTP (`consumeLocked` + `outbox` fake):** consumo transaccional que purga todos los tokens previos del usuario para ese ámbito tras el primer uso válido, verificado en CI mediante reloj inyectable (`now`) sin servidores de correo reales ni `time.Sleep`.

## 4. Pensamiento arquitectónico: Tokens con estado vs JWT para Reset

- **Evita usar JWT sin estado para restablecimiento de contraseña:** un JWT válido por 30 minutos podría reutilizarse 5 veces dentro de esa ventana salvo que mantengas estado en servidor para invalidarlo tras el primer uso. Guardar un hash `SHA-256` de 32 bytes en base de datos es más corto en la URL, revocable al instante y garantizado de un solo uso.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: guardar `plaintextToken` en la columna SQL `tokens.token`
// o no diferenciar `scope` (permitiendo que un enlace de bienvenida cambie la contraseña!).

// INCORRECTO 2: usar UUIDv4 predecibles con `math/rand` o no borrar el token tras usarlo.

// CORRECTO: 160+ bits de `crypto/rand` + guardar solo `sha256.Sum256([]byte(plaintext))` + `Scope` + purga inmediata.
```

### Errores frecuentes
- Revelar en el endpoint *"¿Olvidaste tu contraseña?"* si un correo electrónico existe o no en la base de datos (permite enumeración de usuarios; responde siempre el mismo `202 Accepted` genérico).
- Registrar el enlace de recuperación completo con el token en texto plano dentro de los logs de producción.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** para todo token opaco enviado fuera de banda (correo, SMS, API keys generadas una sola vez).
- **Evitar:** aplicar `SHA-256` directo a contraseñas o PINs cortos elegidos por personas (usa siempre PBKDF2 / Argon2id como en [secure-api](../secure-api/README.md)).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go run ./12-security/token-activation-reset
go test -v -cover ./12-security/token-activation-reset
```

Salida esperada:

```text
user=ana@example.com activated=true outbox-count=1
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [API protegida (PBKDF2 y JWT)](../secure-api/README.md), [Authentication Service](../../projects/authentication-service/README.md) y [Background Email Worker](../../projects/background-email-worker/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 09 — *Let's Go Further***: Cap. 12 (*User Activation & Secure Tokens: hashing tokens with SHA-256, scopes & cleanup*) y Cap. 18 (*Password resets*).
