package handlers

import "net/http"

// RegisterRoutes connects URL paths to their corresponding handlers.
func RegisterRoutes(mux *http.ServeMux, app *App) {
	mux.HandleFunc("/", app.HomeHandler)
	mux.HandleFunc("/ascii-art", app.ShowHandler)
}
