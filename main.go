package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

func main() {
	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/ascii-art", ShowHandler)
	fmt.Println(http.ListenAndServe(":8080", nil))
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func ShowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	if text == "" {
		http.Error(w, "No text was entered. Please enter some text.", http.StatusBadRequest)
		return
	}

	selectbanner := r.FormValue("banner")

	switch selectbanner {
	case "standard":
	case "shadow":
	case "thinkertoy":
	default:
		http.Error(w, "Invalid banner", http.StatusBadRequest)
		return
	}

	err := ValidateInput(text)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	lines, err := LoadBanner(selectbanner + ".txt")
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	result, err := Render(lines, text)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, result)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func ValidateInput(text string) error {
	for _, c := range text {
		if c == '\n' || c == '\r' {
			continue
		}

		if c < 32 || c > 126 {
			return fmt.Errorf("unprintable character")
		}
	}

	return nil
}

func LoadBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	content := string(data)
	lines := strings.Split(content, "\n")

	if len(lines) < 855 {
		return nil, fmt.Errorf("invalid banner file: not enough lines")
	}

	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}

	return lines, nil
}

func GetCharLines(lines []string, c rune) ([]string, error) {
	startLine := (int(c)-32)*9 + 1

	return lines[startLine : startLine+8], nil
}

func RenderLine(banner []string, text string) (string, error) {
	var builder strings.Builder

	for row := 0; row < 8; row++ {
		for _, c := range text {
			charLines, err := GetCharLines(banner, c)
			if err != nil {
				return "", err
			}

			builder.WriteString(charLines[row])
		}

		builder.WriteString("\n")
	}

	return builder.String(), nil
}

func Render(banner []string, input string) (string, error) {
	if input == "" {
		return "", nil
	}

	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	input = strings.ReplaceAll(input, `\n`, "\n")

	parts := strings.Split(input, "\n")

	var builder strings.Builder

	for _, part := range parts {
		if part == "" {
			builder.WriteString("\n")
		} else {
			line, err := RenderLine(banner, part)
			if err != nil {
				return "", err
			}
			builder.WriteString(line)
		}
	}
	return builder.String(), nil
}
