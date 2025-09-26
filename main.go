package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/pkg/errors"

	"notes_test_task/db"
)

type Note struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func main() {
	storage := db.New[Note]()
	http.HandleFunc("/", handler(storage))
	if err := http.ListenAndServe(":8899", nil); err != nil {
		panic(err)
	}
}

func handler(storage *db.Storage[Note]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.RequestURI, "/notes") {
			switch r.Method {
			case http.MethodPost:
				rez, err := handleCreateNote(storage, r.Body)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				returnJson(w, rez)
			case http.MethodGet:
				splitted := strings.Split(r.RequestURI, "/")
				if len(splitted) == 3 {
					rez, err := storage.Get(splitted[2])
					if err != nil {
						http.Error(w, err.Error(), http.StatusNotFound)
						return
					}
					returnJson(w, rez)
					return
				}
				// List all notes.
				rez, err := storage.All()
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				returnJson(w, rez)
			case http.MethodPut:
				splitted := strings.Split(r.RequestURI, "/")
				if len(splitted) == 3 {
					note, err := handleUpdateNote(storage, splitted[2], r.Body)
					if err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					returnJson(w, note)
				}
			case http.MethodDelete:
				splitted := strings.Split(r.RequestURI, "/")
				if len(splitted) == 3 {
					storage.Delete(splitted[2])
					w.WriteHeader(http.StatusOK)
					return
				}
			}
		}
	}
}

func handleUpdateNote(storage *db.Storage[Note], id string, body io.ReadCloser) (Note, error) {
	var note Note
	if err := json.NewDecoder(body).Decode(&note); err != nil {
		return note, errors.Wrap(err, "invalid json")
	}
	note.ID = id
	if err := storage.Update(id, note); err != nil {
		return note, errors.Wrap(err, "update note failed")
	}
	return note, nil
}

func handleCreateNote(storage *db.Storage[Note], reqBody io.ReadCloser) (Note, error) {
	var note Note
	if err := json.NewDecoder(reqBody).Decode(&note); err != nil {
		return note, errors.Wrap(err, "invalid json")
	}
	if len(note.ID) == 0 {
		return note, errors.New("invalid json")
	}
	if err := storage.Create(note.ID, note); err != nil {
		return note, errors.Wrap(err, "create note failed")
	}

	return note, nil
}

func returnJson(w http.ResponseWriter, rez any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(rez); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
