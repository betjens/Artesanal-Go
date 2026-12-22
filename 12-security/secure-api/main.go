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

const passwordIterations = 100000

type claims struct {
	Username string `json:"sub"`
	Role     string `json:"role"`
	Expires  int64  `json:"exp"`
}

type account struct {
	salt []byte
	hash []byte
	role string
}

type limiter struct {
	mu      sync.Mutex
	counts  map[string]int
	resetAt time.Time
	limit   int
}

type claimsContextKey struct{}

// newAccount deriva y guarda la contraseña con un salt aleatorio.
func newAccount(password, role string) (account, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return account{}, err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	return account{salt: salt, hash: hash, role: role}, err
}

// matches compara una contraseña con el hash guardado.
func (value account) matches(password string) bool {
	hash, err := pbkdf2.Key(sha256.New, password, value.salt, passwordIterations, len(value.hash))
	return err == nil && subtle.ConstantTimeCompare(hash, value.hash) == 1
}

// signToken crea un token JWT firmado con HMAC-SHA256.
func signToken(secret []byte, value claims) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(body)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// verifyToken valida firma y expiracion del token.
func verifyToken(secret []byte, token string, now time.Time) (claims, error) {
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
	header, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims{}, errors.New("invalid token")
	}
	var metadata map[string]string
	if json.Unmarshal(header, &metadata) != nil || metadata["alg"] != "HS256" || metadata["typ"] != "JWT" {
		return claims{}, errors.New("invalid token")
	}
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

// allow limita cada direccion de origen a diez solicitudes por minuto.
func (value *limiter) allow(key string, now time.Time) bool {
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

// newHandler registra login, autorizacion, CORS y limite de solicitudes.
func newHandler(secret []byte, allowedOrigin string) (http.Handler, error) {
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
	mux.Handle("GET /admin", authenticate(secret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := r.Context().Value(claimsContextKey{}).(claims)
		if value.Role != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"user": value.Username, "access": "admin"})
	})))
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

// authenticate valida el token Bearer antes de llamar la ruta protegida.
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

// writeJSON serializa una respuesta JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func main() {
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	secret := []byte(os.Getenv("TOKEN_SECRET"))
	if len(secret) < 32 {
		log.Fatal("TOKEN_SECRET must contain at least 32 characters")
	}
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
