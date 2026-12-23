package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type credentialsInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type activationInput struct {
	Token string `json:"token"`
}

type identityPayload struct {
	Username  string `json:"username"`
	Activated bool   `json:"activated"`
}

// newHandler registra los endpoints de registro, activación, sesión e identidad.
func newHandler(store *authStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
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

// decodeCredentials limita el cuerpo y rechaza campos desconocidos o JSON extra.
func decodeCredentials(w http.ResponseWriter, r *http.Request) (credentialsInput, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var input credentialsInput
	if err := decoder.Decode(&input); err != nil {
		return credentialsInput{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return credentialsInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// decodeActivationInput decodifica exactamente un objeto JSON con el token de activación.
func decodeActivationInput(w http.ResponseWriter, r *http.Request) (activationInput, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var input activationInput
	if err := decoder.Decode(&input); err != nil {
		return activationInput{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return activationInput{}, errors.New("request must contain one JSON object")
	}
	return input, nil
}

// bearerToken extrae el token enviado en Authorization.
func bearerToken(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if !strings.HasPrefix(value, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(value, "Bearer ")
}

// writeJSON serializa una respuesta JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// writeError serializa los errores públicos de la API.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
