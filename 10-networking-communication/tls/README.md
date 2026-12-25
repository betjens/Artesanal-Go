# TLS y autenticación mutua mTLS (`tls`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

HTTP en texto plano expone credenciales y datos a interceptación o manipulación en tránsito. **TLS (*Transport Layer Security*)** cifra el canal, garantiza integridad y autentica criptográficamente al servidor ante el cliente. **mTLS (*Mutual TLS*)** añade la verificación inversa: el servidor exige y valida también un certificado X.509 de cliente firmado por una Autoridad Certificadora (CA) de confianza, estableciendo identidad fuerte en ambos extremos para comunicaciones servicio-a-servicio.

## 2. Modelo mental y cómo funciona

En [main_test.go](main_test.go), todo el flujo PKI se construye **en memoria con `crypto/ecdsa`, `crypto/x509` y `crypto/tls`** sin depender de `openssl` ni escribir claves privadas en disco:
1. **CA efímera de pruebas:** se genera un par de claves ECDSA P-256 y un certificado raíz autofirmado con `IsCA: true` y `KeyUsageCertSign`.
2. **Certificados con propósito acotado (*ExtKeyUsage*):**
   - Certificado del servidor: firmado por la CA con `ExtKeyUsageServerAuth` y SAN `DNSNames: ["localhost"]`.
   - Certificado del cliente: firmado por la CA con `ExtKeyUsageClientAuth`.
3. **Política mTLS en el servidor:** `ClientAuth: tls.RequireAndVerifyClientCert`, `ClientCAs: trustedCA` y `MinVersion: tls.VersionTLS12`.
4. **Política estricta en el cliente:** `RootCAs: trustedCA`, `Certificates: [clientCertificate]` y `ServerName: "localhost"`.

## 3. Casos de uso

- **Autenticación mutua máquina-a-máquina (*mTLS* con `RequireAndVerifyClientCert`):** canales internos entre microservicios de pagos, agentes de telemetría en nodos remotos y planos de control donde ambos extremos verifican criptográficamente sus certificados contra un pool explícito `RootCAs`/`ClientCAs`.
- **Certificados X.509 con propósito acotado y SANs (`ExtKeyUsage` + `DNSNames`):** infraestructuras PKI corporativas que emiten certificados diferenciados de servidor (`ExtKeyUsageServerAuth`) y de cliente (`ExtKeyUsageClientAuth`), impidiendo que un cliente comprometido suplante a un servidor TLS.
- **PKI efímera en memoria para pruebas de integración herméticas (`crypto/ecdsa` + `crypto/x509`):** suites de CI que validan handshakes TLS 1.2+/1.3 reales y rechazos de clientes no firmados sin depender del binario `openssl`, sin archivos `.key` en Git y sin certificados estáticos que caduquen meses después.

## 4. Pensamiento arquitectónico y trade-offs

- **Certificados efímeros de test vs PKI de producción:** generar certificados en memoria dentro de `TestMutualTLS` hace que las pruebas sean herméticas, rápidas, inmunes a fechas caducadas en archivos estáticos y libres de claves privadas en Git. En producción, las claves privadas se gestionan fuera del repositorio con rotación automática (ej. ACME, Vault, SPIFFE/cert-manager).
- **Autenticación != Autorización:** mTLS demuestra que el cliente posee una identidad firmada por la CA, pero para limitar *qué acciones* puede ejecutar cada servicio debe complementarse con reglas de autorización (RBAC o ACL sobre el `Subject` / SAN del certificado).

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO: desactivar la validación con InsecureSkipVerify o usar RequireAnyClientCert.
badClientTLS := &tls.Config{
    InsecureSkipVerify: true, // Vulnerable a ataques Man-in-the-Middle (MITM): acepta cualquier atacante.
}
badServerTLS := &tls.Config{
    ClientAuth: tls.RequireAnyClientCert, // Pide certificado, ¡pero NO verifica qué CA lo firmó!
}

// CORRECTO: verificar contra un pool explícito de CAs confiables en ambos lados.
goodServerTLS := &tls.Config{
    MinVersion: tls.VersionTLS12,
    ClientAuth: tls.RequireAndVerifyClientCert,
    ClientCAs:  trustedCA,
}
```

### Errores frecuentes
- Activar `InsecureSkipVerify: true` "temporalmente" para que pase un test local y filtrarlo a producción.
- Subir archivos `.key` o `.pem` con claves privadas al control de versiones.
- Emitir certificados sin *Subject Alternative Names* (`DNSNames` / `IPAddresses`), rechazados por las versiones modernas de Go y TLS.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usar TLS estándar:** en todo borde HTTP expuesto a usuarios o redes no confiables.
- **Usar mTLS:** en comunicación interna servicio-a-servicio donde ambos extremos son procesos controlados capaces de presentar y rotar certificados X.509.
- **Evitar mTLS hacia navegadores de usuarios finales**, donde las sesiones por cookie o tokens OAuth/Bearer son mucho más operables.

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v ./10-networking-communication/tls
```

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [HTTP y JSON](../http-json/README.md) y [API protegida (`12-security`)](../../12-security/secure-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 03 — *Distributed Services with Go***: Cap. 05 (*Security & Access Control: TLS, server/client authentication, mTLS*).
  - **Libro 07 — *Cloud Native Go***: Cap. 5 (*Transport Layer Security, certificates & HTTPS*).
  - **Libro 08 — *Let's Go***: Cap. 9 (*HTTP Security & TLS*).
