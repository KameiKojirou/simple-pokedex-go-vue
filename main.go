package main

import (
	"pokedex-go/routes"
	"net/http"
	"path/filepath"
	"os"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")  // Use specific origin in production
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400")

		// Handle preflight OPTIONS requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Serve the next handler
		next.ServeHTTP(w, r)
	})
}

func main() {	
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", routes.APIRouter()))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Serve static files from frontend/dist
		filePath := filepath.Join("./frontend/dist", r.URL.Path)
		
		// Check if file exists
		_, err := os.Stat(filePath)
		if os.IsNotExist(err) {
			// File doesn't exist, serve index.html for Vue router (SPA)
			http.ServeFile(w, r, "./frontend/dist/index.html")
			return
		}

		// Serve the requested static file
		http.FileServer(http.Dir("./frontend/dist")).ServeHTTP(w, r)
	})

	// Apply CORS middleware to the entire mux
	http.ListenAndServe(":8088", corsMiddleware(mux))
}