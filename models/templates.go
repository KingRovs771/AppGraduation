package models

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/dchest/captcha"
)

type Templates struct {
	templates map[string]*template.Template
}

// GetFreshCaptchaID returns a new captcha ID
func GetFreshCaptchaID() string {
	return captcha.New()
}

// LoadTemplates compiles all HTML templates in the views directory with base layout support
func LoadTemplates() (*Templates, error) {
	tCache := make(map[string]*template.Template)

	// Custom functions inside HTML templates
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"formatTime": func(t *time.Time) string {
			if t == nil {
				return "-"
			}
			monthsID := map[string]string{
				"Jan": "Jan", "Feb": "Feb", "Mar": "Mar",
				"Apr": "Apr", "May": "Mei", "Jun": "Jun",
				"Jul": "Jul", "Aug": "Ags", "Sep": "Sep",
				"Oct": "Okt", "Nov": "Nov", "Dec": "Des",
			}
			s := t.Local().Format("02 Jan 2006, 15:04 WIB")
			for en, id := range monthsID {
				s = strings.Replace(s, en, id, 1)
			}
			return s
		},
		// formatScore: menampilkan nilai float dengan 2 desimal, atau "-" jika nil (NULL)
		"formatScore": func(v *float64) string {
			if v == nil {
				return "-"
			}
			return fmt.Sprintf("%.2f", *v)
		},
	}

	layoutPath := filepath.Join("views", "layouts", "base.html")

	// 1. Compile primary page templates
	pages := []string{
		filepath.Join("views", "index.html"),
		filepath.Join("views", "login_admin.html"),
		filepath.Join("views", "student", "login.html"),
		filepath.Join("views", "student", "verify.html"),
		filepath.Join("views", "student", "announce.html"),
		filepath.Join("views", "student", "twibbon.html"),
		filepath.Join("views", "admin", "dashboard.html"),
	}

	for _, page := range pages {
		name := filepath.Base(page)
		if filepath.Dir(page) == filepath.Join("views", "student") {
			name = "student/" + name
		} else if filepath.Dir(page) == filepath.Join("views", "admin") {
			name = "admin/" + name
		}

		t, err := template.New("base").Funcs(funcMap).ParseFiles(layoutPath, page)
		if err != nil {
			log.Printf("Error parsing template %s: %v", page, err)
			return nil, err
		}
		tCache[name] = t
	}

	// 2. Compile partial templates (HTMX components)
	components, _ := filepath.Glob(filepath.Join("views", "components", "*.html"))
	for _, comp := range components {
		name := "components/" + filepath.Base(comp)
		t, err := template.New(filepath.Base(comp)).Funcs(funcMap).ParseFiles(comp)
		if err != nil {
			log.Printf("Error parsing component %s: %v", comp, err)
			return nil, err
		}
		tCache[name] = t
	}

	log.Printf("Successfully compiled %d HTML templates", len(tCache))
	return &Templates{templates: tCache}, nil
}

// Render renders a full page wrapped in the base layout
func (t *Templates) Render(w io.Writer, name string, data interface{}) {
	tmpl, exists := t.templates[name]
	if !exists {
		log.Printf("Template %s not found in cache", name)
		return
	}

	err := tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Printf("Error rendering template %s: %v", name, err)
	}
}

// RenderPartial renders an individual component (e.g. HTMX swaps) without the base frame
func (t *Templates) RenderPartial(w io.Writer, name string, data interface{}) {
	tmpl, exists := t.templates[name]
	if !exists {
		log.Printf("Partial template %s not found in cache", name)
		return
	}

	// The component's base template name matches its file basename
	baseName := filepath.Base(name)
	err := tmpl.ExecuteTemplate(w, baseName, data)
	if err != nil {
		log.Printf("Error rendering partial template %s: %v", name, err)
	}
}
