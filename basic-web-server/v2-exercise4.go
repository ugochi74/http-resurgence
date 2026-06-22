package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	// if r.URL.Path != "/form" {
	// 	http.Error(w, "this route does not exist", http.StatusNotFound)
	// 	return
	// }
	// if r.Method != http.MethodGet {
	// 	http.Error(w, "wrong get method", http.StatusMethodNotAllowed)
	// 	return
	// }
	if r.Method != http.MethodPost {
		http.Error(w, "wrong post method", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	username := r.FormValue("username")
	language := r.FormValue("language")
	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	if language == "" {
		http.Error(w, "language is required", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Hello, %s you are coding in %s!", username, language)

}
