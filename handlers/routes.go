package handlers

import "net/http"

// RegisterRoutes connects URL paths to their corresponding handlers.
func RegisterRoutes(mux *http.ServeMux, app *App) { //Prepare the directions for future requests.Browser sends a request, Mux selects the handler
	mux.HandleFunc("/", app.HomeHandler) //When the browser sends a request to /, Mux selects HomeHandler.
	mux.HandleFunc("/ascii-art", app.ShowHandler)
}
