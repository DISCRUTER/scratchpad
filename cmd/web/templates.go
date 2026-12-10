package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/discruter/scratchpad/internal/models"
	"github.com/discruter/scratchpad/ui"
)

type TemplateData struct {
	CurrentYear     int
	Pad             models.Pads
	Pads            []models.Pads
	Form            any
	Flash           string
	IsAuthenticated bool
	CSRFToken       string
}

// Template functions
func humanDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("02 Jan 2006 at 15:04")
}

// snippetPreview collapses whitespace and truncates snippet text for board cards.
func snippetPreview(s string) string {
	const maxRunes = 140
	normalized := strings.Join(strings.Fields(s), " ")
	runes := []rune(normalized)
	if len(runes) <= maxRunes {
		return normalized
	}
	return string(runes[:maxRunes-1]) + "…"
}

// expiresIn returns a compact human-readable remaining lifetime for a pad.
func expiresIn(t time.Time) string {
	return expiresInFrom(time.Now().UTC(), t)
}

func expiresInFrom(now, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := t.Sub(now)
	if d <= 0 {
		return "Expiring"
	}
	if d < time.Hour {
		mins := max(1, int(math.Ceil(d.Minutes())))
		return fmt.Sprintf("%dm left", mins)
	}
	if d < 24*time.Hour {
		hours := max(1, int(math.Ceil(d.Hours())))
		return fmt.Sprintf("%dh left", hours)
	}
	if d <= 25*time.Hour {
		return "1d left"
	}
	if d < 30*24*time.Hour {
		days := max(1, int(math.Ceil(d.Hours()/24)))
		return fmt.Sprintf("%dd left", days)
	}
	if d < 350*24*time.Hour {
		months := max(1, int(math.Round(d.Hours()/(24*30))))
		return fmt.Sprintf("%dmo left", months)
	}
	return "1y left"
}

// expiryTier classifies remaining lifetime into urgency tiers for styling.
func expiryTier(t time.Time) string {
	return expiryTierFrom(time.Now().UTC(), t)
}

func expiryTierFrom(now, t time.Time) string {
	if t.IsZero() {
		return "long"
	}
	d := t.Sub(now)
	if d <= 25*time.Hour {
		return "soon"
	}
	if d <= 8*24*time.Hour {
		return "week"
	}
	return "long"
}

// noteTint cycles through sticky-note paper tones on the board.
func noteTint(index int) string {
	tints := [3]string{"canary", "ivory", "peach"}
	if index < 0 {
		index = -index
	}
	return tints[index%len(tints)]
}

// Creating a template.FuncMap
var functions = template.FuncMap{
	"humanDate":      humanDate,
	"snippetPreview": snippetPreview,
	"expiresIn":      expiresIn,
	"expiryTier":     expiryTier,
	"noteTint":       noteTint,
}

func newTemplateCache() (map[string]*template.Template, error) {
	// Making cache map
	cache := make(map[string]*template.Template)
	// Getting all the files that match the filepath glob
	pages, err := fs.Glob(ui.Files, "html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}
	// Iterating through files
	for _, page := range pages {
		// Extracting the base name of the files
		name := filepath.Base(page)

		// List all the templates to be parsed
		patterns := []string{
			"html/base.tmpl",
			"html/partials/*.tmpl",
			page,
		}

		// Parsing template files
		ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files, patterns...)
		if err != nil {
			return nil, err
		}

		// Adding templates to cache map
		cache[name] = ts
	}
	return cache, nil
}
