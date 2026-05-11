package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

func OpenDB(dsn string) error {
	var err error
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
	email TEXT PRIMARY KEY NOT NULL,
	password_hash TEXT NOT NULL
)`); err != nil {
		return err
	}
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS refresh_tokens (
	token TEXT PRIMARY KEY NOT NULL,
	email TEXT NOT NULL,
	expires_at INTEGER NOT NULL
)`); err != nil {
		return err
	}
	return seedDemoUser()
}

func seedDemoUser() error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO users (email, password_hash) VALUES (?, ?)`, "student@example.com", string(hash))
	return err
}

func getPasswordHash(email string) (string, error) {
	var h string
	err := db.QueryRow(`SELECT password_hash FROM users WHERE email = ?`, email).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return h, err
}

func insertUser(email, passwordHash string) error {
	_, err := db.Exec(`INSERT INTO users (email, password_hash) VALUES (?, ?)`, email, passwordHash)
	return err
}

func newRefreshToken(email string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	exp := time.Now().Add(7 * 24 * time.Hour).Unix()
	_, err := db.Exec(`INSERT INTO refresh_tokens (token, email, expires_at) VALUES (?, ?, ?)`, token, email, exp)
	if err != nil {
		return "", err
	}
	return token, nil
}

func consumeRefreshToken(token string) (email string, err error) {
	var exp int64
	err = db.QueryRow(`SELECT email, expires_at FROM refresh_tokens WHERE token = ?`, token).Scan(&email, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("unknown refresh token")
	}
	if err != nil {
		return "", err
	}
	if time.Now().Unix() > exp {
		_, _ = db.Exec(`DELETE FROM refresh_tokens WHERE token = ?`, token)
		return "", errors.New("refresh token expired")
	}
	return email, nil
}
