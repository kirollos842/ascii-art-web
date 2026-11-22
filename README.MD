# ASCII-Art-Web

## Description

ASCII-Art-Web is a web application made with Go and HTML. It lets a user enter text, choose a banner style (**standard**, **shadow**, or **thinkertoy**), and see the generated ASCII art below the form in a web browser.

The Go HTTP server runs locally on port `8080`.

## Authors

- Demiana Ayad (`#dayad`)
- Kirollos Ayad (`#kayad`)
- Mohamed Ibrahim (`#mibrahim`)

## Usage

1. Install Go.
2. Open a terminal in the project folder.
3. Make sure `standard.txt`, `shadow.txt`, and `thinkertoy.txt` are next to `main.go`, and `index.html` is inside `templates/`.
4. Start the server:

   ```bash
   go run .
   ```

5. Open `http://localhost:8080` in your browser.
6. Enter text, select a banner, and click **Generate ASCII Art**.
7. The generated art appears underneath the form.

The program accepts printable ASCII characters and line breaks. It returns an error for empty input or unsupported characters.

## Implementation Details

- **Server:** `net/http` starts the web server and handles requests.
- **Home page:** `GET /` loads `templates/index.html` with `html/template`.
- **Form:** `POST /ascii-art` receives the `text` and `banner` values.
- **Validation:** `ValidateInput()` checks the text, and `ShowHandler()` checks empty input and the selected banner.
- **Banner files:** `LoadBanner()` reads the selected banner `.txt` file into lines.
- **Characters:** `GetCharLines()` locates a character's eight ASCII-art rows using `(int(c) - 32) * 9 + 1`.
- **Rendering:** `RenderLine()` builds each row using `strings.Builder`. `Render()` combines the output for multiple input lines.
- **Results:** `ShowHandler()` sends the generated string to the HTML template, which displays it inside `<pre>` to preserve spacing.
- **Errors:** The server handles bad requests (400), missing resources (404), and internal errors (500).

Only Go standard-library packages are used.
