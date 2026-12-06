package handlers

import (
	"ascii-art-web/internal/renderer"
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"
	"sync"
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
	data.Input = strings.ReplaceAll(r.FormValue("text"), "\r\n", "\n")
	data.Target = strings.ReplaceAll(r.FormValue("target"), "\r\n", "\n")
	banner := r.FormValue("banner")
	alignment := r.FormValue("alignment")
	submittedColor := r.FormValue("color")

	data.Alignment = validateAlignment(alignment)
	bannerValid := validBanner(banner)
	if bannerValid {
		data.Banner = banner
	}
	color, colorErr := validateColor(submittedColor)
	if colorErr == nil {
		data.Color = color
	}

	if strings.TrimSpace(data.Input) == "" {
		renderFormError(w, data, "text", "Text cannot be empty. Enter text to generate ASCII art.")
		return
	}
	if !bannerValid {
		renderFormError(w, data, "banner", "Invalid banner. Choose Standard, Shadow, or Thinkertoy.")
		return
	}
	if colorErr != nil {
		renderFormError(w, data, "color", "Invalid color. Choose a color from the list.")
		return
	}
	if len(data.Target) > len(data.Input) {
		renderFormError(w, data, "target", "Target cannot be longer than text. Shorten the target or leave it blank.")
		return
	}
	shapes, err := renderer.GetShapes(data.Banner)
	if err != nil {
		internalServerError(w, err)
		return
	}
	if err := validateTarget(data.Target, shapes); err != nil {
		if errors.Is(err, renderer.ErrUnsupportedCharacter) {
			renderFormError(w, data, "target", "Unsupported character in the target. Use printable ASCII characters.")
		} else {
			internalServerError(w, err)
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
			renderFormError(w, data, "text", "Unsupported character in the text. Use printable ASCII characters and newlines.")
		} else {
			internalServerError(w, err)
		}
		return
	}

	if len(data.Lines) != 0 {
		data.CopyText = renderer.PlainText(data.Lines)
	}
	renderPage(w, http.StatusOK, data)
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

func renderFormError(w http.ResponseWriter, data PageData, field, message string) {
	data.Error = &formError{Field: field, Message: message}
	renderPage(w, http.StatusBadRequest, data)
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
