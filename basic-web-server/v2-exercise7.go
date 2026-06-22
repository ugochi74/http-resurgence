package main

import (
	//"fmt"
	"html/template"
	"net/http"
)

const tmplStr = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
</head>
<body>
    <h1>{{.Title}}</h1>
    <p>{{.Body}}</p>
</body>
</html>
`

type DataPage struct {
	Title string
	Body  string
}

var tmpl = template.Must(template.New("page").Parse(tmplStr)) //http.Error(w, "error loading template", http.StatusInternalServerError)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "this route does not exit", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "wrong get method", http.StatusMethodNotAllowed)
		return
	}

	err := tmpl.Execute(w, DataPage{})
	if err != nil {
		http.Error(w, "template execution failed", http.StatusInternalServerError)
		return
	}
}

func renderHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/render" {
		http.Error(w, "this route does not exit", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "wrong get method", http.StatusMethodNotAllowed)
		return
	}

	title := r.URL.Query().Get("title")
	body := r.URL.Query().Get("body")

	if title == "" || body == "" {
		http.Error(w, "title and body are required", http.StatusBadRequest)
		return
	}

	file := DataPage{
		Title: title,
		Body:  body,
	}

	w.Header().Set("Content-Type", "text/html")
	err := tmpl.Execute(w, file)
	if err != nil {
		http.Error(w, "template execution failed", http.StatusInternalServerError)
		return
	}

}
