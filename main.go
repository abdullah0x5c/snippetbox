package main

import (
	"log"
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

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", home)
	mux.HandleFunc("/snippet/view/{id}", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)

	log.Print("Server on port 6969")

	err := http.ListenAndServe(":6969", mux)
	log.Fatal(err)

}
