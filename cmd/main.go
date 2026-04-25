package main

import (
	"crm/internal/handlers"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("CRM API running..."))
	})
	r.Get("/contacts", handlers.GetContacts)

	http.ListenAndServe(":8080", r)

}
