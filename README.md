# ASCII Art Web

ASCII Art Web turns printable ASCII text into multiline banners. It uses Go's standard library, server-rendered HTML, CSS, and vanilla JavaScript.

## Run locally

Install Go 1.26.4 or later, as declared in `go.mod`. Node.js is optional and is only needed for the JavaScript syntax checks below.

```sh
git clone https://github.com/alimaamoun333/ascii-art-web.git
cd ascii-art-web
go run .
```

Open the app at [localhost:8080](http://localhost:8080). Run the server from the repository root so it can find `banners/`, `templates/`, and `static/`.

## Using the generator

1. Enter printable ASCII text. Newlines and consecutive blank lines are supported.
2. Select Standard, Shadow, or Thinkertoy, then choose Left, Center, Right, or Justify. The default is Standard, Left, and Black.
3. Choose Black, Red, Green, Yellow, Blue, Magenta, Cyan, or White. Leave **Text to color** blank to color the whole banner. A target colors case-sensitive matches within individual input lines. An unmatched target leaves the art in its default foreground.
4. Select **Generate ASCII Art**. Wide artwork scrolls within the result panel. **Clear Text** clears the textarea and keeps the other settings.
5. Select **Copy ASCII Art** to copy the canonical plain text, including its spaces and blank lines. Clipboard text excludes colors and the extra gaps that CSS adds for visual justification. Clipboard access requires a secure context, such as HTTPS or trusted localhost, plus browser permission. Some platforms, including Windows, may represent the copied line breaks as CRLF.

The **Dark theme** button saves your choice in browser storage. Without a saved choice, the site follows the system preference when available and falls back to dark. If storage access fails, the choice applies to the current page.

## Form limits and HTTP responses

- The encoded `POST /ascii-art` body can contain up to **16 KiB (16,384 bytes)**. The body limit includes encoding and any additional fields.
- Text can contain up to **1,024 bytes** after CRLF-to-LF normalization. Printable ASCII characters and normalized line breaks each count as one byte. Empty or whitespace-only text is rejected, and the target cannot be longer than the text. The server rejects excess input without truncating it.
- The browser submits `application/x-www-form-urlencoded`. The handler also accepts multipart form fields.

| Route or response | Behavior |
| --- | --- |
| `GET /` | Displays the generator and its defaults. |
| `POST /ascii-art` | Generates artwork and returns an HTML page. |
| `/static/` | Serves stylesheets and scripts. |
| `400 Bad Request` | An unreadable form or failed input validation shows an inline error. Parsed, valid form choices are preserved on application validation errors. |
| `404 Not Found` | The route or asset is unknown. |
| `405 Method Not Allowed` | A generator route received an unsupported method. The `Allow` header lists the permitted method. |
| `413 Content Too Large` | The encoded request body exceeds the limit. |
| `500 Internal Server Error` | A generation failure shows a generic inline error and preserves form values. A template failure returns a generic plain-text response. Detailed internal errors go to the server log. |

```sh
curl -i http://localhost:8080/ascii-art \
  --data-urlencode 'text=Hello World' \
  --data 'banner=shadow&alignment=justify&color=cyan&target=World'
```

## Architecture

| Location | Responsibility |
| --- | --- |
| `main.go` | HTTP routing and static-file serving. |
| `internal/handlers` | Bounded request parsing, validation, form state, and buffered HTML responses. |
| `internal/banner` and `banners/` | Load the eight-row glyph definitions from banner files. |
| `internal/renderer` | Generate plain or structured artwork and assemble plain text for Copy. |
| `internal/justify` | Split input into blocks and mark the internal gaps that CSS can expand. |
| `internal/layout` | Map target matches onto rendered glyph boundaries. |
| `templates/index.html` and `static/` | Accessible form and results, responsive styling, theme persistence, and clipboard controls. |

## Run the checks

```sh
go vet ./...
go build ./...
go test -count=1 ./...
go test -race ./...
```

The race check requires a compatible Go and C toolchain. If Node.js is installed, check the browser scripts with:

```sh
node --check static/js/theme.js
node --check static/js/clipboard.js
```

## Known limitations

- Artwork uses printable ASCII input. Color targets match within a single logical line.
- A target that spans words can also color a repeated fragment within one of the matched words.
- The form and generator work without JavaScript. The theme toggle, Clipboard button, and Clear Text rely on JavaScript.
- The built-in server uses plain HTTP. A non-local deployment needs HTTPS for browser clipboard access.
