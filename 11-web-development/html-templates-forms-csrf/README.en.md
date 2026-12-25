# `html/template` Templates, Embedded Static Assets, Forms, and CSRF (`html-templates-forms-csrf`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

Server-side rendered (SSR) web applications in Go do not need external frameworks: `html/template`, `embed.FS`, and `net/http` provide layout composition, **automatic context-aware XSS escaping**, static asset serving, HTML form validation, and composable middleware chains. Following **Book 08 (*Let's Go*, Ch. 1, 4, 5, 7, 10, and 12)**, this unit also implements **anti-CSRF protection**, which is essential whenever browsers send cookies automatically.

## 2. Mental Model and How It Works

In [main.go](main.go) and `ui/`:
1. **Template caching and two-step buffered rendering (`newWebApp` and `render`):**
   - `template.ParseFS` compiles `base.tmpl.html` and `snippets.tmpl.html` **once at startup**, avoiding disk/FS parsing on every HTTP request.
   - `render` executes the template into an in-memory **`bytes.Buffer`** first. If a dynamic error occurs mid-template, the server returns a clean `500 Internal Server Error` instead of flushing half an HTML page with a premature `200 OK` over the socket.
2. **Automatic context-aware XSS escaping (`html/template` vs `text/template`):**
   - Never use `text/template` for HTML. `html/template` analyzes whether a variable is interpolated inside an HTML body, attribute, URL, or JS context and escapes dangerous characters (`<script>` -> `&lt;script&gt;`).
3. **Forms, repopulation, and the Post/Redirect/Get pattern (`POST /snippets`):**
   - When validation fails, it responds with `422 Unprocessable Entity`, re-rendering the form with per-field errors and the user's previously typed input preserved.
   - When validation succeeds, it redirects with `303 See Other` (`GET /snippets`) so refreshing the browser does not resubmit the `POST`.
4. **CSRF protection (*Double-Submit Cookie* in constant time):**
   - `GET /snippets` issues a 256-bit (`crypto/rand`) `HttpOnly` + `SameSite=Lax` cookie and embeds the same token inside `<input type="hidden" name="csrf_token">`.
   - An external attacker site (`evil.example`) can trigger a cross-site `POST`, but the browser's *Same-Origin Policy* prevents it from reading the token to populate the hidden form field; `validCSRF` compares cookie and form field using `subtle.ConstantTimeCompare` and blocks mismatches with `403 Forbidden`.
5. **Composable middleware chain (`recoverPanic(secureHeaders(mux))`):**
   - `secureHeaders` sets `Content-Security-Policy`, `X-Content-Type-Options: nosniff`, and `X-Frame-Options: DENY`.
   - `recoverPanic` catches any `panic` inside the request goroutine and sets `Connection: close` + `500`.

## 3. Real-World Use Cases

- **Single-binary B2B portals and internal admin consoles (`embed.FS` + `bytes.Buffer`):** operational dashboards deployed without a Node/bundler pipeline that cache templates at startup and render into an intermediate buffer so runtime template errors return a clean `500` rather than half-flushed HTML.
- **Safe rendering of user-generated text (`html/template`):** ticketing tools, comment threads, or code-snippet portals where automatic context-aware escaping across HTML bodies, attributes, URLs, and scripts neutralizes XSS payloads.
- **Transactional HTML form workflows (`422` + `303` Post/Redirect/Get + CSRF):** login pages, OAuth consent screens, and account settings forms that repopulate invalid submissions with `422`, prevent duplicate `POST`s on browser refresh via `303 See Other`, and block cross-site forgeries using constant-time *Double-Submit Cookie* verification.
- **Edge HTTP hardening (`secureHeaders` + `recoverPanic`):** composable middleware pipelines enforcing `Content-Security-Policy`, `X-Frame-Options: DENY`, and `nosniff` across every route while isolating unexpected handler panics with `Connection: close`.

## 4. Architectural Thinking and Trade-offs

- **SSR with `html/template` vs JSON API + SPA:** SSR eliminates CORS headaches, heavy client hydration, and `localStorage` token management, delivering secure HTML from the first TCP packet; in exchange, form interactions navigate or swap HTML fragments rather than driving rich client-side state.

## 5. Bad vs Good

```go
// BAD 1: importing `text/template` instead of `html/template` (opens a critical XSS vulnerability!)
// or calling `tmpl.ExecuteTemplate(w, ...)` directly on ResponseWriter without an intermediate buffer.

// BAD 2: accepting cookie-authenticated POST forms without verifying a CSRF token / Sec-Fetch-Site.

// GOOD: `html/template` + intermediate `bytes.Buffer` + constant-time CSRF check + Post-Redirect-Get (303).
```

### Common Mistakes
- Failing to bound `r.Body` with `http.MaxBytesReader` before calling `r.ParseForm()` (by default Go allows up to 10 MiB for URL-encoded forms).
- Forgetting `Connection: close` when recovering from a `panic` in HTTP/1.1 or HTTP/2 after response state becomes uncertain.

## 6. When to Use / When to Avoid

- **Use it:** for every HTML interface served by Go.
- **Avoid casting arbitrary user strings to `template.HTML(userInput)`** (that deliberately bypasses `html/template` XSS escaping!).

## 7. Running and Testing

From the repository root:

```powershell
go test -v -cover ./11-web-development/html-templates-forms-csrf
go run ./11-web-development/html-templates-forms-csrf
```

*(Listens on `:8091`; open `http://localhost:8091/snippets`).*

## 8. Related Topics and Bibliographic References

- **Related to:** [HTTP Cookie Sessions](../session-cookie/README.en.md), [Tooling and `embed.FS`](../../00-foundations/tooling-embed-tags/README.en.md), and [Notes REST API](../notes-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 08 — *Let's Go***: Ch. 1 (*Templates & static files*), Ch. 4 (*Template caching & buffered runtime error handling*), Ch. 5 (*Middleware: security headers & panic recovery*), Ch. 7 (*HTML Forms & Validation*), Ch. 10 (*CSRF protection*), Ch. 12 (`embed.FS`), and Ch. 13 (*Testing HTML forms*).
