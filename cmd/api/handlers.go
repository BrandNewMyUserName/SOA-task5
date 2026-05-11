package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if creds.Email == "" || creds.Password == "" {
		writeErrorJSON(w, http.StatusBadRequest, "email and password required")
		return
	}
	hash, err := getPasswordHash(creds.Email)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	if hash == "" {
		writeErrorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(creds.Password)) != nil {
		writeErrorJSON(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	access, err := generateAccessToken(creds.Email)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	_, _ = db.Exec(`DELETE FROM refresh_tokens WHERE email = ?`, creds.Email)
	rt, err := newRefreshToken(creds.Email)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "could not issue refresh token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message":        "authenticated",
		"token":          access,
		"refresh_token": rt,
	})
}

func VerifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	tok := bearerToken(r)
	if tok == "" {
		writeErrorJSON(w, http.StatusUnauthorized, "missing bearer token")
		return
	}
	claims, err := validateAccessToken(tok)
	if err != nil {
		writeErrorJSON(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}
	sub, _ := claims["sub"].(string)
	writeJSON(w, http.StatusOK, map[string]any{
		"authorized": true,
		"email":      sub,
	})
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if creds.Email == "" || creds.Password == "" {
		writeErrorJSON(w, http.StatusBadRequest, "email and password required")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	if err := insertUser(creds.Email, string(hash)); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeErrorJSON(w, http.StatusConflict, "email already registered")
			return
		}
		writeErrorJSON(w, http.StatusInternalServerError, "server error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "registered"})
}

func RefreshHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body RefreshBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if body.RefreshToken == "" {
		writeErrorJSON(w, http.StatusBadRequest, "refresh_token required")
		return
	}
	email, err := consumeRefreshToken(body.RefreshToken)
	if err != nil {
		writeErrorJSON(w, http.StatusUnauthorized, err.Error())
		return
	}
	access, err := generateAccessToken(email)
	if err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "ok",
		"token":   access,
	})
}
