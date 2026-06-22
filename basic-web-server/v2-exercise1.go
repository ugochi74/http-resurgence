package main


import (
	"fmt"
	"net/http"
)

func methodinspectorHandler(w http.ResponseWriter, r *http.Request) {
    message := fmt.Sprintf(r.Method, "You made a %s request")
	fmt.Fprint(w, message)
}

