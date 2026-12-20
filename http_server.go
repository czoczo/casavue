// HTTP server code

package main

import (
	"encoding/json"
	"fmt"
	log "github.com/sirupsen/logrus"
	"net/http"
)

func initHttpServer() {
	// Define a handler function to handle HTTP requests

	http.HandleFunc("/api/v1", entriesApiHandler)

	// avatars.go
	http.HandleFunc("/avatars/", avatarHandler)

	// icons.go
	http.HandleFunc("/icons/", iconProxyHandler)

	// statuses.go
	http.HandleFunc("/statusCheck/", statusCheckHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Serve the file using the file server
		log.Info("Filesystem request: ", r.Method, " ", r.URL.Path)
		http.FileServer(http.Dir(compiledVuePath)).ServeHTTP(w, r)
	})

	// Specify the port to listen on
	port := 8080
	addr := fmt.Sprintf(":%d", port)

	// Start the HTTP server
	log.Info("Server is running on ", addr)
	err := http.ListenAndServe(addr, securityHeaders(http.DefaultServeMux))
	if err != nil {
		log.Fatal("Error starting server: ", err)
	}
}

// securityHeaders sets the headers every response carries. The dashboard names and links
// to the internal services it watches, so it must not be framed nor sniffed as anything
// else than it is, and only code it was built of may run in it.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// the icons of the items are fetched by the browser from the item's own origin,
		// so img-src cannot be narrowed down to this server
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src * data:; connect-src 'self'; "+
			"script-src 'self'; style-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func entriesApiHandler(w http.ResponseWriter, r *http.Request) {
	log.Info("Api request: ", r.Method, " ", r.URL.Path)
	// Set the content type to JSON
	w.Header().Set("Content-Type", "application/json")

	items := dashboardItems.get()
	if !*staticMode {
		// the dashboard loads its icons from this server, which is the only way
		// the browser gets them from the hosts refusing a foreign page
		items = proxiedIcons(items)
	}

	// Marshal the dashboardItems to JSON
	jsonData, err := json.Marshal(items)
	if err != nil {
		http.Error(w, "Error marshalling JSON", http.StatusInternalServerError)
		return
	}

	// Write the JSON data to the response writer
	w.Write(jsonData)
}
