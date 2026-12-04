package main

import (
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/asciiart"
	"ascii-art-web/handlers"
)

func main() {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("failed to parse HTML template: %v", err)
	}

	banners := make(map[string][]string)
	availableBanners := make([]handlers.BannerOption, 0, 3)
	bannerNames := []string{"standard", "shadow", "thinkertoy"}

	for _, name := range bannerNames {
		lines, err := asciiart.LoadBanner(name + ".txt")
		if err != nil {
			log.Printf("banner %q is unavailable: %v", name, err)
			continue
		}

		banners[name] = lines
		availableBanners = append(availableBanners, handlers.BannerOption{
			Name: name,
		})
	}

	if len(availableBanners) == 0 {
		log.Println("warning: no banner files were loaded; the server will start without banner options")
	}

	app := &handlers.App{
		Tmpl:             tmpl,
		Banners:          banners,
		AvailableBanners: availableBanners,
	}

	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux, app)

	log.Println("server listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
