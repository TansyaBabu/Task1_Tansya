// Starts the API on http://localhost:8080. The tests do not need this.
package main

import (
	"crypto/rand"
	"log"
	"net/http"
	"os"
	"time"

	"go-api-testing/handlers"
	"go-api-testing/store"
)

func main() {
	s := store.New()

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = rand.Text()
		log.Println("admin password for this run:", password)
	}
	if _, err := s.AddUser("Admin", "admin@example.com", password, store.RoleAdmin); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{Addr: "localhost:8080", Handler: handlers.New(s), ReadHeaderTimeout: 5 * time.Second}
	log.Println("listening on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
