# ASCII Art Web

A small Go HTTP application that converts user input into ASCII art.

## Project structure

```text
ascii-art-web/
├── main.go
├── go.mod
├── handlers/
│   ├── handlers.go
│   └── routes.go
├── asciiart/
│   ├── validate.go
│   ├── banner.go
│   └── render.go
├── templates/
│   └── index.html
├── standard.txt
├── shadow.txt
└── thinkertoy.txt
```

## Run

```bash
go run .
```

Open http://localhost:8080.

Banner files are loaded once at startup. If a banner file is missing or invalid, that option is omitted while the server continues to start.
