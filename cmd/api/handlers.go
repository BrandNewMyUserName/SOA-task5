package main

import (
    "encoding/json"
    "net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
    var creds Credentials
    _ = json.NewDecoder(r.Body).Decode(&creds)

    if creds.Email == "student@example.com" && creds.Password == "secret123" {
        json.NewEncoder(w).Encode(map[string]string{
            "message": "authenticated",
            "token":   "demo.jwt.token",
        })
        return
    }

    http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func VerifyHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Token is valid (placeholder logic)"))
}
