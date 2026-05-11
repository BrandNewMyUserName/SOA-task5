package main

import (
	"log"
	"net/http"
	"os"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func main() {
	dsn := os.Getenv("SQLITE_DSN")
	if dsn == "" {
		dsn = "file:auth.db?_pragma=busy_timeout(5000)"
	}
	if err := OpenDB(dsn); err != nil {
		log.Fatal(err)
	}

	mux := routes()
	handler := loggingMiddleware(mux)

	addr := ":8081"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("Starting authentication service on %s ...", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
