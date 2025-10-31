package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"notes-api/internal/handler"
	"notes-api/internal/repository"
	"notes-api/internal/service"
)

func main() {
	db := repository.NewDB()
	defer db.Close()

	repo := repository.NewNoteRepository(db)
	svc := service.NewNoteService(repo)
	h := handler.NewNoteHandler(svc)

	r := chi.NewRouter()

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	r.Post("/notes", h.CreateNote)
	r.Get("/notes", h.GetNotes)
	r.Get("/notes/{id}", h.GetNoteById)
	r.Put("/notes/{id}", h.UpdateNote)
	r.Delete("/notes/{id}", h.DeleteNote)

	log.Println("Server started on :8080")
	http.ListenAndServe(":8080", r)
}
