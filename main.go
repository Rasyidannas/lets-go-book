package main

import (
	// "fmt"
	"log"
	"net/http"
)

//Define a home handler/controller function which writes a byte slice containing
func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Snippetbox")) // thi as the response body
}

// Add a snipetView handler function.
func snippetView(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a specific snippet..."))
}

// Add a snippetCreate handler function.
func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Displa a form for creating a new snippet..."))
}

func main() {
	// Register the two new handler functions and corresponding route patterns with
	// the servemux, in exactly the same way that we did before.
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home) // Restrict this riute to exact matches on / only or stop our home handler catch all routes. 
	mux.HandleFunc("/snippet/view", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)

	log.Print("starting server on :4000")

	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
