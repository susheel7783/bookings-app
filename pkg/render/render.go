package render // Defines the package for rendering logic

import (
	"bytes"         // For creating a temporary buffer to store the HTML before sending
	"fmt"           // For printing error messages
	"html/template" // Go's built-in engine for safe HTML rendering
	"log"           // For logging critical errors
	"net/http"      // To write the final output to the browser
	"path/filepath" // To find and manipulate file paths on your computer

	"github.com/susheel7783/pkg/config" // To access the global app settings
	"github.com/susheel7783/pkg/models" // To use the TemplateData structure
)

// functions can hold custom functions that you want to use inside your HTML files
var functions = template.FuncMap{}

// app stores a pointer to the global configuration
var app *config.AppConfig

// NewTemplates gives this package access to the global app configuration
func NewTemplates(a *config.AppConfig) {
	app = a
}

// AddDefaultData is a helper to add data that should be on EVERY page (like CSRF tokens)
func AddDefaultData(td *models.TemplateData) *models.TemplateData {
	return td // Right now it just returns the data unchanged
}

// RenderTemplate is the main function called by your handlers to show a page
func RenderTemplate(w http.ResponseWriter, tmpl string, td *models.TemplateData) {
	var tc map[string]*template.Template

	// If UseCache is true, get templates from memory. Otherwise, read from disk (for development).
	if app.UseCache {
		tc = app.TemplateCache
	} else {
		tc, _ = CreateTemplateCache()
	}

	// Try to find the specific template (e.g., "home.page.tmpl") in the cache
	t, ok := tc[tmpl]
	if !ok {
		log.Fatal("Could not get template from template cache")
	}

	// Create a buffer (temporary storage in RAM) to hold the rendered HTML
	buf := new(bytes.Buffer)

	// Add any universal data (like session info or tokens)
	td = AddDefaultData(td)

	// Execute the template: combine the HTML file with your Go data (td) and save to buffer
	_ = t.Execute(buf, td)

	// Finally, write the finished HTML from the buffer to the browser (ResponseWriter)
	_, err := buf.WriteTo(w)
	if err != nil {
		fmt.Println("error writing template to browser", err)
	}
}

// CreateTemplateCache scans your project and builds a map of all your HTML templates
func CreateTemplateCache() (map[string]*template.Template, error) {
	myCache := map[string]*template.Template{}

	// Find all files ending in ".page.tmpl" in the templates folder
	pages, err := filepath.Glob("./templates/*.page.tmpl")
	if err != nil {
		return myCache, err
	}

	// Loop through each "page" file found
	for _, page := range pages {
		name := filepath.Base(page) // Get just the filename (e.g., "home.page.tmpl")

		// Start a new template set and parse the page file
		ts, err := template.New(name).Funcs(functions).ParseFiles(page)
		if err != nil {
			return myCache, err
		}

		// Look for any "layout" files (like headers/footers) to include with the page
		matches, err := filepath.Glob("./templates/*.layout.tmpl")
		if err != nil {
			return myCache, err
		}

		// If layout files exist, parse them and attach them to this template set
		if len(matches) > 0 {
			ts, err = ts.ParseGlob("./templates/*.layout.tmpl")
			if err != nil {
				return myCache, err
			}
		}

		// Add the finished, ready-to-use template to our cache map
		myCache[name] = ts
	}

	return myCache, nil
}
