package main

import (
	"log"
	"net/http"
	"path/filepath"
	"runtime"
)

func staticFilePath(name string) string {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return filepath.Join("static", name)
	}

	return filepath.Join(filepath.Dir(currentFile), "static", name)
}

func homePage(w http.ResponseWriter, r *http.Request) {
	// Render the home html page from the static folder
	http.ServeFile(w, r, staticFilePath("home.html"))
}

func coursePage(w http.ResponseWriter, r *http.Request) {
	// Render the course html page
	http.ServeFile(w, r, staticFilePath("courses.html"))
}

func aboutPage(w http.ResponseWriter, r *http.Request) {
	// Render the about html page
	http.ServeFile(w, r, staticFilePath("about.html"))
}

func contactPage(w http.ResponseWriter, r *http.Request) {
	// Render the contact html page
	http.ServeFile(w, r, staticFilePath("contact.html"))
}

func healthzPage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", homePage)
	mux.HandleFunc("/home", homePage)
	mux.HandleFunc("/courses", coursePage)
	mux.HandleFunc("/about", aboutPage)
	mux.HandleFunc("/contact", contactPage)
	mux.HandleFunc("/healthz", healthzPage)
}

func main() {
	mux := http.NewServeMux()
	registerRoutes(mux)

	log.Println("Server listening on http://0.0.0.0:8080")
	err := http.ListenAndServe("0.0.0.0:8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
