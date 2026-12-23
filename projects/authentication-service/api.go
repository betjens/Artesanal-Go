// ES: Adaptador HTTP del servicio de autenticación para registro, activación y gestión de sesiones.
// EN: HTTP adapter of the authentication service for registration, activation, and session management.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// ES: credentialsInput representa las credenciales enviadas al registrar o iniciar sesión.
// EN: credentialsInput represents the credentials submitted when registering or logging in.
type credentialsInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ES: activationInput contiene el token de un solo uso para activar una cuenta.
// EN: activationInput holds the one-time token used to activate an account.
type activationInput struct {
	Token string `json:"token"`
}

// ES: identityPayload expone la identidad autenticada y su estado de activación.
// EN: identityPayload exposes the authenticated identity and its activation status.
type identityPayload struct {
	Username  string `json:"username"`
	Activated bool   `json:"activated"`
}

// ES: newHandler registra los endpoints HTTP de salud, registro, activación, sesión e identidad.
// EN: newHandler registers the health, registration, activation, session, and identity HTTP endpoints.
func newHandler(store *authStore) http.Handler {
	// ES: Inicializa el multiplexor HTTP y el endpoint de verificación de salud.
	// EN: Initialize the HTTP multiplexer and the health check endpoint.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// ES: Registra nuevos usuarios y emite su token de activación inicial.
	// EN: Register new users and issue their initial activation token.
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		input, err := decodeCredentials(w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		activationToken, err := store.registerWithToken(input.Username, input.Password)
		if errors.Is(err, errUserExists) {
			writeError(w, http.StatusConflict, "user already exists")
			return
		} else if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"activation_token": activationToken})
	})

	// ES: Consume el token de activación de un solo uso para marcar la cuenta como verificada.
	// EN: Consume the one-time activation token to mark the account as verified.
	mux.HandleFunc("POST /activations", func(w http.ResponseWriter, r *http.Request) {
		input, err := decodeActivationInput(w, r)
		if err != nil || strings.TrimSpace(input.Token) == "" {
			writeError(w, http.StatusBadRequest, "invalid activation request")
			return
		}
		username, err := store.activate(input.Token)
		if errors.Is(err, errInvalidActivationToken) {
			writeError(w, http.StatusUnauthorized, "invalid or expired activation token")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not activate user")
			return
		}
		writeJSON(w, http.StatusOK, identityPayload{Username: username, Activated: true})
	})

	// ES: Valida credenciales y crea una sesión autenticada con token Bearer.
	// EN: Validate credentials and create an authenticated session with a Bearer token.
	mux.HandleFunc("POST /sessions", func(w http.ResponseWriter, r *http.Request) {
		input, err := decodeCredentials(w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		token, err := store.login(input.Username, input.Password)
		if errors.Is(err, errInvalidCredentials) {
			writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create session")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"token": token})
	})

	// ES: Devuelve la identidad asociada al token Bearer y permite revocar la sesión activa.
	// EN: Return the identity bound to the Bearer token and allow revoking the active session.
	mux.HandleFunc("GET /me", func(w http.ResponseWriter, r *http.Request) {
		username, activated, err := store.authenticateIdentity(bearerToken(r))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		writeJSON(w, http.StatusOK, identityPayload{Username: username, Activated: activated})
	})
	mux.HandleFunc("DELETE /sessions", func(w http.ResponseWriter, r *http.Request) {
		if err := store.logout(bearerToken(r)); err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// ES: decodeCredentials limita el tamaño del cuerpo y rechaza campos desconocidos o JSON adicional.
// EN: decodeCredentials bounds the body size and rejects unknown fields or trailing JSON data.
func decodeCredentials(w http.ResponseWriter, r *http.Request) (credentialsInput, error) {
	// ES: Configura el decodificador estricto con límite de 4 KiB.
	// EN: Configure the strict decoder with a 4 KiB payload cap.
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var input credentialsInput
	if err := decoder.Decode(&input); err != nil {
		return credentialsInput{}, err
	}

	// ES: Verifica que no existan valores JSON adicionales tras el primer objeto.
	// EN: Verify that no extra JSON values follow the first object.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return credentialsInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// ES: decodeActivationInput decodifica exactamente un objeto JSON con el token de activación.
// EN: decodeActivationInput decodes single-object JSON payloads carrying the activation token.
func decodeActivationInput(w http.ResponseWriter, r *http.Request) (activationInput, error) {
	// ES: Limita la lectura a 4 KiB y prohíbe atributos no declarados.
	// EN: Bound body reads to 4 KiB and disallow undeclared attributes.
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var input activationInput
	if err := decoder.Decode(&input); err != nil {
		return activationInput{}, err
	}

	// ES: Exige EOF inmediato después del objeto principal.
	// EN: Require immediate EOF right after the primary object.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return activationInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// ES: bearerToken extrae el token enviado en la cabecera Authorization con esquema Bearer.
// EN: bearerToken extracts the token sent in the Authorization header under the Bearer scheme.
func bearerToken(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if !strings.HasPrefix(value, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(value, "Bearer ")
}

// ES: writeJSON serializa una respuesta JSON con el código de estado HTTP indicado.
// EN: writeJSON serializes a JSON response with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: writeError serializa un mensaje de error público en formato JSON estándar.
// EN: writeError serializes a public error message in the standard JSON format.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
