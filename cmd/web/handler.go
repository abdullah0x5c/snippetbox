package main

import (
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Us.\n"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	if intID, err := strconv.Atoi(id); err != nil || intID < 1 {
		http.NotFound(w, r)
		return
	}

	w.Write([]byte("Show Snippet " + id + " Here.\n"))

}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create Snippet Here.\n"))
}

func snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	w.Header()["X-XSS-Protection"] = []string{"1; mode=block;"}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Save a new snipet"))
}
