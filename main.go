package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func staticFilePath(name string) string {
	var candidates []string

	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "static", name))
	}

	candidates = append(candidates, filepath.Join("static", name))

	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "static", name))
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return filepath.Join("static", name)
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
