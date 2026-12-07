package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/asciiart"
)

type App struct {
	Tmpl             *template.Template
	Banners          map[string][]string
	AvailableBanners []BannerOption
}

type BannerOption struct {
	Name string
}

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

	var buf bytes.Buffer

	if err := app.Tmpl.Execute(&buf, data); err != nil {
		log.Printf("failed to execute home template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Write(buf.Bytes())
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

	var buf bytes.Buffer

	if err := app.Tmpl.Execute(&buf, data); err != nil {
		log.Printf("failed to execute result template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Write(buf.Bytes())
}
