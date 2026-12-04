package handlers

import (
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/asciiart"
)

// App holds the dependencies required by the HTTP handlers.
type App struct {
	Tmpl             *template.Template
	Banners          map[string][]string
	AvailableBanners []BannerOption
}

// BannerOption represents a banner available in the HTML form.
type BannerOption struct {
	Name string
}

// PageData is the data passed to the HTML template.
type PageData struct {
	Banners []BannerOption
	Result  string
}

func (app *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	data := PageData{
		Banners: app.AvailableBanners,
	}

	if err := app.Tmpl.Execute(w, data); err != nil {
		log.Printf("failed to execute home template: %v", err)
		return
	}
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

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	if text == "" {
		http.Error(w, "No text was entered. Please enter some text.", http.StatusBadRequest)
		return
	}

	selectedBanner := r.FormValue("banner")
	lines, ok := app.Banners[selectedBanner]
	if !ok {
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

	if err := app.Tmpl.Execute(w, data); err != nil {
		log.Printf("failed to execute result template: %v", err)
		return
	}
}
