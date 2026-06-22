package main

import (
	"fmt"
	"net/http"
)

func main() {
	mainmux := http.NewServeMux()
    mainmux.HandleFunc("/method-inspector", methodinspectorHandler)
	mainmux.HandleFunc("/echo", echoHandler)
	mainmux.HandleFunc("/headers", headersHandler)
	mainmux.HandleFunc("/form", formHandler)
	mainmux.HandleFunc("/status", statusHandler)
	mainmux.HandleFunc("/", homeHandler)
	mainmux.HandleFunc("/render", renderHandler)

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("/v1/ping", pingHandler)
	apiMux.HandleFunc("/v1/greet", greetHandler)
	mainmux.Handle("/api/", http.StripPrefix("/api", apiMux))
	fmt.Println("Server is running on http://localhost:8080/")
	http.ListenAndServe(":8080", mainmux)
	//http.ListenAndServe(":8080", nil)

}
