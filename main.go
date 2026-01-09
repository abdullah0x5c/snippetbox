package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Us."))
}

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/", home)

	log.Print("Server on port 6969")

	err := http.ListenAndServe(":6969", mux)

	log.Fatal(err)

}
