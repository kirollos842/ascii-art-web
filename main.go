package main //Prepares the HTML and banner files.

import (
	"ascii-art-web/asciiart"
	"ascii-art-web/handlers"
	"html/template"
	"log"
	"net/http"
)

func main() {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("failed to parse HTML template: %v", err) // print formatted msg terminate using os.exist(1) ,display value of variable include err msg

	}
	banners := make(map[string][]string)                    // store files during start up
	availableBanners := make([]handlers.BannerOption, 0, 3) // make a slice from banneroption in handlers package, len 0 cap 3
	bannerNames := []string{"standard", "shadow", "thinkertoy"}

	for _, name := range bannerNames { // to load each file and store it in handlers banner
		lines, err := asciiart.LoadBanner(name + ".txt")
		if err != nil {
			log.Printf("banner %q is unavailable: %v", name, err) //Prints a formatted message without terminating the program. %q Displays a string surrounded by quotation marks.
			continue
		}

		banners[name] = lines
		availableBanners = append(availableBanners, handlers.BannerOption{ // successful loaded banner
			Name: name,
		})
	}

	if len(availableBanners) == 0 {
		log.Println("warning: no banner files were loaded; the server will start without banner options") //Prints a message followed by a newline.

	}

	app := &handlers.App{
		Tmpl:             tmpl,
		Banners:          banners,
		AvailableBanners: availableBanners,
	}

	mux := http.NewServeMux()         //  Creates an empty HTTP router.
	handlers.RegisterRoutes(mux, app) // Registers the URL paths and their corresponding handlers.

	log.Println("server listening on http://localhost:8080") //Prints a message followed by a newline.
	log.Fatal(http.ListenAndServe(":8080", mux))             //Prints a message and terminates the program using os.Exit(1).
} //Starts the server
