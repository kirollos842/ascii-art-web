package handlers

import (
	"bytes" // Used to create a buffer to temporarily store the generated HTML.
	"html/template"
	"log"
	"net/http"
	"ascii-art-web/asciiart"
)

// App holds the dependencies required by the HTTP handlers.
type App struct { // Stores everything we prepared.
	Tmpl             *template.Template // store the parsed templ file html
	Banners          map[string][]string // Banners stores the file CONTENT 855 after LoadBanner() loads them. store the content after loadbanner in the memory
	AvailableBanners []BannerOption // Stores only the names of successfully loaded banners.
}

// BannerOption represents a banner available in the HTML form.
type BannerOption struct {
	Name string
}

// PageData is the data passed to the HTML template.
type PageData struct {
	Banners []BannerOption // display available banner option
	Result  string // display the generated ascii art
}

func (app *App) HomeHandler(w http.ResponseWriter, r *http.Request) { // w Provided by Go to write the HTTP response. r Provided by Go, containing the client's HTTP request.
	if r.URL.Path != "/" {
		http.NotFound(w, r) // r contains information such as the requested URL, method, headers and body.
		return
	}

	if r.Method != http.MethodGet { // GET Request the homepage
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	data := PageData{
		Banners: app.AvailableBanners, // to connect the app struct with pagedata now it has banner files names
		// result is there but empty zero value no generated ascii art yet
	}

	var buf bytes.Buffer // Creates an empty temporary storage in memory before executing the template.

	if err := app.Tmpl.Execute(&buf, data); err != nil { // Combines the HTML template with data and writes the generated HTML into the buffer instead of w.
		log.Printf("failed to execute home template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError) // Sends error 500 if template execution fails.
		return
	}

	w.Write(buf.Bytes()) // Retrieves the generated HTML from the buffer and writes it into the HTTP response after successful execution.
}

func (app *App) ShowHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ascii-art" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil { // Organizes the text and banner as key into a map inside the request value user unput
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text") // Retrieves the values from the parsed information in parseform
	if text == "" {
		http.Error(w, "No text was entered. Please enter some text.", http.StatusBadRequest)
		return
	}

	selectedBanner := r.FormValue("banner") // Retrieves the values from the parsed information in parseform
	lines, ok := app.Banners[selectedBanner] // ok confirms that the banner exists.retrieves the selected banner's file contents from the map stored in App.
	if !ok { // It checks whether the selected banner exists in the map.
		http.Error(w, "Invalid or unavailable banner", http.StatusBadRequest)
		return
	}

	if err := asciiart.ValidateInput(text); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	result, err := asciiart.Render(lines, text)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Banners: app.AvailableBanners,
		Result:  result,
	}

	var buf bytes.Buffer // Creates an empty temporary storage in memory before executing the template.

	if err := app.Tmpl.Execute(&buf, data); err != nil { // Combines the HTML template with the banner options and generated ASCII art and writes the HTML into the buffer.
		log.Printf("failed to execute result template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError) // Sends error 500 if template execution fails.
		return
	}

	w.Write(buf.Bytes()) // Sends the completed HTML containing the ASCII art to the browser through the response writer.
}