# Plantillas `html/template`, Estáticos Embebidos, Formularios y CSRF (`html-templates-forms-csrf`)

> 🌐 **Idioma / Language:** **Español** | [English](README.en.md)

## 1. Definición y por qué existe

Las aplicaciones web renderizadas en servidor (SSR) en Go no necesitan frameworks externos: `html/template`, `embed.FS` y `net/http` proporcionan composición de layouts, **escape contextual automático contra XSS**, servicio de activos estáticos, validación de formularios HTML y cadenas de middleware composables. Siguiendo **Libro 08 (*Let's Go*, Cap. 1, 4, 5, 7, 10 y 12)**, esta unidad añade además **protección anti-CSRF** imprescindible cuando el navegador envía cookies automáticamente.

## 2. Modelo mental y cómo funciona

En [main.go](main.go) y `ui/`:
1. **Caché de plantillas y renderizado en dos pasos (`newWebApp` y `render`):**
   - `template.ParseFS` compila `base.tmpl.html` y `snippets.tmpl.html` **una sola vez al iniciar**, evitando parsear archivos en cada petición HTTP.
   - `render` ejecuta la plantilla primero contra un **`bytes.Buffer` en memoria**. Si ocurre un error dinámico en mitad de la plantilla, devuelve un `500 Internal Server Error` limpio en lugar de haber volcado ya mitad del HTML con `200 OK` al socket.
2. **Escape contextual automático contra XSS (`html/template` vs `text/template`):**
   - Nunca uses `text/template` para HTML. `html/template` analiza si una variable se inserta en cuerpo HTML, atributo, URL o JS y escapa caracteres peligrosos (`<script>` -> `&lt;script&gt;`).
3. **Formularios, re-poblado y patrón Post/Redirect/Get (`POST /snippets`):**
   - Si la validación falla, responde `422 Unprocessable Entity` re-renderizando el formulario con los errores por campo y el texto que el usuario había escrito.
   - Si tiene éxito, redirige con `303 See Other` (`GET /snippets`) para que recargar el navegador no reenvíe el `POST`.
4. **Protección CSRF (*Double-Submit Cookie* en tiempo constante):**
   - `GET /snippets` emite una cookie `HttpOnly` + `SameSite=Lax` de 256 bits (`crypto/rand`) e incrusta el mismo token en `<input type="hidden" name="csrf_token">`.
   - Un sitio atacante externo (`evil.example`) puede disparar un `POST` cruzado, pero la *Same-Origin Policy* le impide leer el token para rellenar el campo oculto; `validCSRF` compara cookie y campo con `subtle.ConstantTimeCompare` y bloquea con `403 Forbidden`.
5. **Cadena composable de middlewares (`recoverPanic(secureHeaders(mux))`):**
   - `secureHeaders` añade `Content-Security-Policy`, `X-Content-Type-Options: nosniff` y `X-Frame-Options: DENY`.
   - `recoverPanic` captura cualquier `panic` dentro de la goroutine de la petición y fija `Connection: close` + `500`.

## 3. Casos de uso

- **Portales B2B y consolas internas en un único binario (`embed.FS` + `bytes.Buffer`):** paneles operativos desplegados sin pipeline Node/bundler que cachean plantillas al arrancar y renderizan en un buffer intermedio para devolver un `500` limpio en vez de HTML truncado ante errores de ejecución.
- **Renderizado seguro de contenido generado por usuarios (`html/template`):** sistemas de tickets, comentarios o *snippets* donde el escape contextual automático en cuerpo HTML, atributos, URLs y JS neutraliza inyecciones XSS sin sanitización manual propensa a olvidos.
- **Flujos transaccionales de formularios HTML (`422` + `303` Post/Redirect/Get + CSRF):** pantallas de login, consentimiento OAuth o configuración de cuenta que re-pueblan entradas inválidas con `422`, evitan reenvíos duplicados al recargar con `303 See Other` y bloquean peticiones cruzadas forjadas comparando el token *Double-Submit Cookie* en tiempo constante.
- **Endurecimiento transversal en el borde HTTP (`secureHeaders` + `recoverPanic`):** cadenas de middleware que aplican `Content-Security-Policy`, `X-Frame-Options: DENY` y `nosniff` a todas las vistas, cerrando ordenadamente la conexión (`Connection: close`) si una petición sufre un `panic` inesperado.

## 4. Pensamiento arquitectónico y trade-offs

- **SSR con `html/template` vs API JSON + SPA:** SSR elimina problemas de CORS, hidratación pesada en cliente y gestión de tokens en `localStorage`, entregando HTML seguro desde el primer paquete TCP; a cambio, cada interacción de formulario navega o usa fragmentos HTML en vez de estado rico en cliente.

## 5. Incorrecto vs Correcto (*Bad vs Good*)

```go
// INCORRECTO 1: importar `text/template` en vez de `html/template` (abre vulnerabilidad XSS crítica!)
// o ejecutar `tmpl.ExecuteTemplate(w, ...)` directo sobre ResponseWriter sin buffer intermedio.

// INCORRECTO 2: aceptar formularios POST autenticados por cookie sin verificar token CSRF / Sec-Fetch-Site.

// CORRECTO: `html/template` + `bytes.Buffer` intermedio + validación CSRF en tiempo constante + Post-Redirect-Get (303).
```

### Errores frecuentes
- No limitar `r.Body` con `http.MaxBytesReader` antes de llamar `r.ParseForm()` (por defecto Go permite hasta 10 MiB en formularios URL-encoded).
- Olvidar `Connection: close` al recuperarse de un `panic` en HTTP/1.1 / HTTP/2 cuando el estado de la respuesta quedó incierto.

## 6. Cuándo usarlo / Cuándo evitarlo

- **Usarlo:** en toda interfaz HTML servida por Go.
- **Evitar convertir cadenas arbitrarias de usuarios a `template.HTML(userInput)`** (desactiva deliberadamente el escape XSS de `html/template`!).

## 7. Ejecución y pruebas

Desde la raíz del repositorio:

```powershell
go test -v -cover ./11-web-development/html-templates-forms-csrf
go run ./11-web-development/html-templates-forms-csrf
```

*(Escucha en `:8091`; abre `http://localhost:8091/snippets`).*

## 8. Relacionado y referencias bibliográficas

- **Relacionado con:** [Sesiones con cookie HTTP](../session-cookie/README.md), [Tooling y `embed.FS`](../../00-foundations/tooling-embed-tags/README.md) y [API REST de notas](../notes-api/README.md).
- **Libros de referencia ([catálogo](../../references/books.md)):**
  - **Libro 08 — *Let's Go***: Cap. 1 (*Templates & static files*), Cap. 4 (*Template caching & buffered runtime error handling*), Cap. 5 (*Middleware: security headers & panic recovery*), Cap. 7 (*HTML Forms & Validation*), Cap. 10 (*CSRF protection*), Cap. 12 (`embed.FS`) y Cap. 13 (*Testing HTML forms*).
