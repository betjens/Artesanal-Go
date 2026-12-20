# Seguridad

Ejemplos pequeños de controles de seguridad implementados con la biblioteca estándar.

- [API protegida](secure-api/README.md): derivación de contraseñas, token firmado, autorización por rol, CORS y límite de solicitudes.
- [TLS y mTLS](../10-networking-communication/tls/README.md): cifrado del transporte y autenticación de ambos extremos.

El ejemplo de API usa un token Bearer, que no se envía automáticamente por el navegador; por eso el flujo no depende de cookies y no expone una operación con riesgo de CSRF.
