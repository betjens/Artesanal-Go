// ES: Demuestra derivacion PBKDF2-SHA256, tokens JWT firmados con HMAC, autorizacion por rol, CORS estricto y rate limiting por IP.
// EN: Demonstrates PBKDF2-SHA256 password hashing, HMAC-signed JWT tokens, role-based authorization, strict CORS, and per-IP rate limiting.
package main

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"artesanal-go/internal/envfile"
)

// ES: passwordIterations define el factor de trabajo de PBKDF2 para encarecer ataques de fuerza bruta.
// EN: passwordIterations defines the PBKDF2 work factor to slow down brute-force attacks.
const passwordIterations = 100000

// ES: claims contiene la identidad, el rol y la expiracion Unix codificados en el cuerpo del token JWT.
// EN: claims holds the subject identity, role, and Unix expiration encoded in the JWT payload.
type claims struct {
	Username string `json:"sub"`
	Role     string `json:"role"`
	Expires  int64  `json:"exp"`
}

// ES: account almacena el salt aleatorio, el hash derivado de la contrasena y el rol asignado.
// EN: account stores the random salt, the derived password hash, and the assigned role.
type account struct {
	salt []byte
	hash []byte
	role string
}

// ES: limiter contabiliza peticiones por cliente dentro de una ventana fija de un minuto.
// EN: limiter tracks per-client request counts within a fixed one-minute window.
type limiter struct {
	mu      sync.Mutex
	counts  map[string]int
	resetAt time.Time
	limit   int
}

// ES: claimsContextKey evita colisiones al inyectar claims autenticados en context.Context.
// EN: claimsContextKey prevents key collisions when storing authenticated claims in context.Context.
type claimsContextKey struct{}

// ES: newAccount deriva y guarda la contrasena usando PBKDF2-SHA256 con un salt aleatorio de 128 bits.
// EN: newAccount derives and stores the password using PBKDF2-SHA256 with a random 128-bit salt.
func newAccount(password, role string) (account, error) {
	// ES: Generar salt unico de 16 bytes y derivar clave de 32 bytes con PBKDF2.
	// EN: Generate a unique 16-byte salt and derive a 32-byte key with PBKDF2.
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return account{}, err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	return account{salt: salt, hash: hash, role: role}, err
}

// ES: matches compara una contrasena candidata contra el hash guardado en tiempo constante.
// EN: matches compares a candidate password against the stored hash in constant time.
func (value account) matches(password string) bool {
	hash, err := pbkdf2.Key(sha256.New, password, value.salt, passwordIterations, len(value.hash))
	return err == nil && subtle.ConstantTimeCompare(hash, value.hash) == 1
}

// ES: signToken crea un token JWT compacto firmado con HMAC-SHA256 (HS256).
// EN: signToken creates a compact JWT token signed with HMAC-SHA256 (HS256).
func signToken(secret []byte, value claims) (string, error) {
	// ES: Serializar cabecera y claims en JSON y codificarlos en Base64URL sin relleno.
	// EN: Serialize header and claims as JSON and encode them using unpadded Base64URL.
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(body)

	// ES: Calcular la firma HMAC-SHA256 sobre los segmentos firmables y concatenarla.
	// EN: Compute the HMAC-SHA256 signature over the signing input and append it.
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// ES: verifyToken valida estructura, algoritmo esperado, firma HMAC y vigencia temporal del token.
// EN: verifyToken validates token structure, expected algorithm, HMAC signature, and expiration time.
func verifyToken(secret []byte, token string, now time.Time) (claims, error) {
	// ES: Separar los tres segmentos JWT y verificar la firma HMAC antes de confiar en el contenido.
	// EN: Split the three JWT segments and verify the HMAC signature before trusting any payload data.
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return claims{}, errors.New("invalid token")
	}
	unsigned := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return claims{}, errors.New("invalid token")
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return claims{}, errors.New("invalid token")
	}

	// ES: Exigir explicitamente alg=HS256 y typ=JWT para prevenir ataques de confusion de algoritmo.
	// EN: Explicitly require alg=HS256 and typ=JWT to prevent algorithm confusion attacks.
	header, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims{}, errors.New("invalid token")
	}
	var metadata map[string]string
	if json.Unmarshal(header, &metadata) != nil || metadata["alg"] != "HS256" || metadata["typ"] != "JWT" {
		return claims{}, errors.New("invalid token")
	}

	// ES: Decodificar los claims y rechazar tokens cuya marca `exp` ya haya vencido.
	// EN: Decode claims and reject tokens whose `exp` timestamp has already passed.
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims{}, errors.New("invalid token")
	}
	var result claims
	if err := json.Unmarshal(body, &result); err != nil || result.Expires <= now.Unix() {
		return claims{}, errors.New("invalid or expired token")
	}
	return result, nil
}

// ES: allow limita cada direccion de origen al numero maximo de solicitudes permitidas por minuto.
// EN: allow limits each client address to the maximum number of requests permitted per minute.
func (value *limiter) allow(key string, now time.Time) bool {
	// ES: Reiniciar contadores si expiro la ventana actual y verificar presupuesto del cliente.
	// EN: Reset counters if the current window expired and check the client's remaining budget.
	value.mu.Lock()
	defer value.mu.Unlock()
	if !now.Before(value.resetAt) {
		value.counts = make(map[string]int)
		value.resetAt = now.Add(time.Minute)
	}
	if value.counts[key] >= value.limit {
		return false
	}
	value.counts[key]++
	return true
}

// ES: newHandler registra login, autorizacion RBAC, validacion CORS y limite de tasa por cliente.
// EN: newHandler wires login, RBAC authorization, CORS validation, and per-client rate limiting.
func newHandler(secret []byte, allowedOrigin string) (http.Handler, error) {
	// ES: Sembrar cuenta administrativa de demostracion e inicializar el limitador de solicitudes.
	// EN: Seed demo administrative account and initialize the request rate limiter.
	admin, err := newAccount("demo", "admin")
	if err != nil {
		return nil, err
	}
	accounts := map[string]account{"admin": admin}
	requestLimiter := &limiter{counts: make(map[string]int), resetAt: time.Now().Add(time.Minute), limit: 10}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ES: POST /login autentica credenciales contra PBKDF2 y emite un JWT con TTL de 15 minutos.
	// EN: POST /login authenticates credentials against PBKDF2 and issues a JWT with a 15-minute TTL.
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		user, found := accounts[input.Username]
		if !found || !user.matches(input.Password) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		token, err := signToken(secret, claims{Username: input.Username, Role: user.role, Expires: time.Now().Add(15 * time.Minute).Unix()})
		if err != nil {
			http.Error(w, "could not issue token", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"token": token})
	})

	// ES: GET /admin exige token Bearer valido y verifica que el rol en los claims sea admin.
	// EN: GET /admin requires a valid Bearer token and verifies that the claim role is admin.
	mux.Handle("GET /admin", authenticate(secret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := r.Context().Value(claimsContextKey{}).(claims)
		if value.Role != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"user": value.Username, "access": "admin"})
	})))

	// ES: Envolver el mux con validacion de Origin CORS, soporte preflight OPTIONS y rate limiting.
	// EN: Wrap the mux with CORS Origin validation, OPTIONS preflight handling, and rate limiting.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin != allowedOrigin {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		key, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			key = r.RemoteAddr
		}
		if !requestLimiter.allow(key, time.Now()) {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		mux.ServeHTTP(w, r)
	}), nil
}

// ES: authenticate valida el token Bearer de Authorization e inyecta los claims en el contexto.
// EN: authenticate validates the Authorization Bearer token and injects claims into the request context.
func authenticate(secret []byte, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		value, err := verifyToken(secret, token, time.Now())
		if err != nil || token == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), claimsContextKey{}, value)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ES: writeJSON serializa una respuesta JSON con su codigo de estado HTTP.
// EN: writeJSON serializes a JSON response along with its HTTP status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: main valida la longitud minima de TOKEN_SECRET e inicia el servidor HTTP seguro.
// EN: main validates the minimum TOKEN_SECRET length and starts the secure HTTP server.
func main() {
	// ES: Cargar .env opcional y exigir un secreto HMAC de al menos 32 bytes.
	// EN: Load optional .env file and enforce an HMAC secret of at least 32 bytes.
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	secret := []byte(os.Getenv("TOKEN_SECRET"))
	if len(secret) < 32 {
		log.Fatal("TOKEN_SECRET must contain at least 32 characters")
	}

	// ES: Construir el handler con origen permitido y arrancar el servidor con timeouts defensivos.
	// EN: Build the handler with allowed origin and start the server with defensive timeouts.
	serverHandler, err := newHandler(secret, "http://localhost:3000")
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":8082",
		Handler:           serverHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
