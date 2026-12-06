package handlers

import (
	"ascii-art-web/internal/renderer"
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

const (
	maxFormBodyBytes = 16 * 1024
	maxTextBytes     = 1024
)

var (
	tmpl     *template.Template
	tmplErr  error
	tmplOnce = new(sync.Once)
)

type PageData struct {
	Art              string
	Lines            []renderer.RenderedLine
	CopyText         string
	Input            string
	Banner           string
	Alignment        string
	Color            string
	Target           string
	ColorWholeResult bool
	Error            *formError
}

type formError struct {
	Field   string
	Message string
}

func defaultPageData() PageData {
	return PageData{Banner: "standard", Alignment: "left", Color: "black"}
}

func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	renderPage(w, http.StatusOK, defaultPageData())
}

func Generate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	data := defaultPageData()
	if err := parseSubmittedForm(w, r); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			renderFormError(w, http.StatusRequestEntityTooLarge, data, "", "The submitted form is too large. Shorten the text or target and try again.")
		} else {
			renderFormError(w, http.StatusBadRequest, data, "", "The submitted form could not be read. Reload the page and submit it again.")
		}
		return
	}
	data.Input = strings.ReplaceAll(r.Form.Get("text"), "\r\n", "\n")
	data.Target = strings.ReplaceAll(r.Form.Get("target"), "\r\n", "\n")
	banner := r.Form.Get("banner")
	alignment := r.Form.Get("alignment")
	submittedColor := r.Form.Get("color")

	data.Alignment = validateAlignment(alignment)
	bannerValid := validBanner(banner)
	if bannerValid {
		data.Banner = banner
	}
	color, colorErr := validateColor(submittedColor)
	if colorErr == nil {
		data.Color = color
	}

	if len(data.Input) > maxTextBytes {
		renderFormError(w, http.StatusBadRequest, data, "text", fmt.Sprintf("Text is too long. Enter at most %d bytes of text.", maxTextBytes))
		return
	}
	if strings.TrimSpace(data.Input) == "" {
		renderFormError(w, http.StatusBadRequest, data, "text", "Text cannot be empty. Enter text to generate ASCII art.")
		return
	}
	if !bannerValid {
		renderFormError(w, http.StatusBadRequest, data, "banner", "Invalid banner. Choose Standard, Shadow, or Thinkertoy.")
		return
	}
	if colorErr != nil {
		renderFormError(w, http.StatusBadRequest, data, "color", "Invalid color. Choose a color from the list.")
		return
	}
	if len(data.Target) > len(data.Input) {
		renderFormError(w, http.StatusBadRequest, data, "target", "Target cannot be longer than text. Shorten the target or leave it blank.")
		return
	}
	shapes, err := renderer.GetShapes(data.Banner)
	if err != nil {
		renderGenerationError(w, data, err)
		return
	}
	if err := validateTarget(data.Target, shapes); err != nil {
		if errors.Is(err, renderer.ErrUnsupportedCharacter) {
			renderFormError(w, http.StatusBadRequest, data, "target", "Unsupported character in the target. Use printable ASCII characters.")
		} else {
			renderGenerationError(w, data, err)
		}
		return
	}

	target := data.Target
	data.ColorWholeResult = strings.TrimSpace(target) == ""
	if data.ColorWholeResult {
		target = ""
	}
	if data.Alignment == "justify" || !data.ColorWholeResult {
		data.Lines, err = renderer.GenerateBlocks(data.Input, data.Banner, target)
	} else {
		data.Art, err = renderer.GenerateArt(data.Input, data.Banner)
	}
	if err != nil {
		if errors.Is(err, renderer.ErrUnsupportedCharacter) {
			renderFormError(w, http.StatusBadRequest, data, "text", "Unsupported character in the text. Use printable ASCII characters and newlines.")
		} else {
			renderGenerationError(w, data, err)
		}
		return
	}

	if len(data.Lines) != 0 {
		data.CopyText = renderer.PlainText(data.Lines)
	}
	renderPage(w, http.StatusOK, data)
}

func parseSubmittedForm(w http.ResponseWriter, r *http.Request) error {
	body := http.MaxBytesReader(w, r.Body, maxFormBodyBytes)

	// Read the whole bounded body so the limit also covers unparsed data,
	// including a multipart epilogue or a body with an unsupported content type.
	raw, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))

	if err := r.ParseForm(); err != nil {
		return err
	}
	err = r.ParseMultipartForm(maxFormBodyBytes)
	if errors.Is(err, http.ErrNotMultipart) {
		return nil
	}
	return err
}

func validBanner(banner string) bool {
	switch banner {
	case "standard", "shadow", "thinkertoy":
		return true
	default:
		return false
	}
}

func validateColor(color string) (string, error) {
	switch color {
	case "black", "red", "green", "yellow", "blue", "magenta", "cyan", "white":
		return color, nil
	case "":
		return "black", nil
	default:
		return "", errors.New("invalid color")
	}
}

func validateTarget(target string, shapes map[rune][]string) error {
	for _, char := range target {
		if char == '\n' {
			continue
		}
		_, err := renderer.RenderCharacter(shapes, char)
		if err != nil {
			return err
		}
	}
	return nil
}

func validateAlignment(alignment string) string {
	switch alignment {
	case "left", "center", "right", "justify":
		return alignment
	default:
		return "left"
	}
}

func renderFormError(w http.ResponseWriter, status int, data PageData, field, message string) {
	data.Error = &formError{Field: field, Message: message}
	renderPage(w, status, data)
}

func renderGenerationError(w http.ResponseWriter, data PageData, err error) {
	log.Printf("ASCII art generation failed: %v", err)
	renderFormError(w, http.StatusInternalServerError, data, "", "Something went wrong while generating your ASCII art. Try again later.")
}

func internalServerError(w http.ResponseWriter, err error) {
	log.Printf("ASCII art request failed: %v", err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

func renderPage(w http.ResponseWriter, status int, data PageData) {
	tmplOnce.Do(func() {
		tmpl, tmplErr = template.ParseFiles("templates/index.html")
	})
	if tmplErr != nil {
		internalServerError(w, tmplErr)
		return
	}
	if tmpl == nil {
		internalServerError(w, errors.New("template not loaded"))
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		internalServerError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("Writing ASCII art response failed: %v", err)
	}
}
