package handlers

import (
	"bytes" // Provides the Buffer type for temporary storage.
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/asciiart"
)

// App stores everything we prepared in main.go.
type App struct {
	Tmpl             *template.Template // Stores the parsed HTML template.
	Banners          map[string][]string // Stores banner names as keys and file contents as values.
	AvailableBanners []BannerOption // Stores the names of successfully loaded banners.
}

// BannerOption defines what one dropdown option contains.
type BannerOption struct {
	Name string
}

// PageData carries the information needed by the HTML template.
type PageData struct {
	Banners []BannerOption // Available banner names for the dropdown.
	Result  string // Generated ASCII art.
}

func (app *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	// app gives access to the resources prepared in main.go.
	// w writes the HTTP response.
	// r contains the client's HTTP request.

	if r.URL.Path != "/" {
		http.NotFound(w, r) // Returns 404 if the path is incorrect.
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet) // Tells the browser that GET is the only supported method.
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	data := PageData{
		Banners: app.AvailableBanners, // Connects App to PageData by passing the available banner names.
		// Result exists but is empty because no ASCII art has been generated yet.
	}

	var buf bytes.Buffer // Creates temporary storage in memory before executing the template.

	if err := app.Tmpl.Execute(&buf, data); err != nil {
		// Combines the template with PageData and writes the generated HTML into the buffer.
		log.Printf("failed to execute home template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError) // Returns 500 if execution fails.
		return
	}

	w.Write(buf.Bytes()) // Retrieves the completed HTML from the buffer and writes it into the HTTP response.
}

func (app *App) ShowHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/ascii-art" {
		http.NotFound(w, r) // Returns 404 if the path is incorrect.
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost) // Tells the browser that POST is the only supported method.
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		// Organizes submitted form data into a map inside the request.
		// Keys: text and banner. Values: the user's input and selected banner.
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text") // Retrieves the user's text from the parsed form.

	if text == "" {
		http.Error(w, "No text was entered. Please enter some text.", http.StatusBadRequest)
		return
	}

	selectedBanner := r.FormValue("banner") // Retrieves the selected banner name from the parsed form.

	lines, ok := app.Banners[selectedBanner]
	// lines retrieves the selected banner's file contents from the map stored in App.
	// ok confirms whether the selected banner exists in the map.

	if !ok {
		// Rejects the request if the selected banner does not exist.
		http.Error(w, "Invalid or unavailable banner", http.StatusBadRequest)
		return
	}

	if err := asciiart.ValidateInput(text); err != nil {
		// Calls validate.go to check whether the user's characters are supported.
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	result, err := asciiart.Render(lines, text)
	// Calls render.go using the banner's drawing lines and the user's text.
	// result stores the generated ASCII art.

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Banners: app.AvailableBanners, // Passes the available banner names to HTML.
		Result:  result, // Passes the generated ASCII art to HTML.
	}

	var buf bytes.Buffer // Creates temporary storage before executing the template.

	if err := app.Tmpl.Execute(&buf, data); err != nil {
		// Combines the template with the banner names and generated ASCII art.
		// Writes the generated HTML into the buffer instead of the response.
		log.Printf("failed to execute result template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Write(buf.Bytes()) // Sends the completed HTML to the browser after successful execution.
}