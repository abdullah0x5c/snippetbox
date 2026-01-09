package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	files := []string{
		"./ui/html/pages/home.html",
		"./ui/html/pages/base.html",
		"./ui/html/partials/nav.html",
	}

	ts, err := template.ParseFiles(files...)

	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error 0x000", http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)

	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error 0x001", http.StatusInternalServerError)
	}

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
