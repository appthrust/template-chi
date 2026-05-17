package main

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

type response struct {
	Service            string `json:"service"`
	DatabaseConfigured bool   `json:"databaseConfigured"`
}

func status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response{Service: "chi", DatabaseConfigured: os.Getenv("DATABASE_URL") != ""})
}

func main() {
	r := chi.NewRouter()
	r.Get("/", status)
	r.Get("/healthz", status)
	if err := http.ListenAndServe(":8080", r); err != nil {
		panic(err)
	}
}
