package handlers // Defines this file as part of the handlers package

import (
	"net/http" // Standard library for handling web requests and responses

	"github.com/susheel7783/pkg/config" // Import for the global AppConfig
	"github.com/susheel7783/pkg/models" // Import for data structures (TemplateData)
	"github.com/susheel7783/pkg/render" // Import for the template rendering logic
)

// Repo is a global pointer to the Repository; this is how the app connects the logic
var Repo *Repository

// Repository holds the application configuration so handlers can access it
type Repository struct {
	App *config.AppConfig
}

// NewRepo creates a new Repository instance and links it to the AppConfig
func NewRepo(a *config.AppConfig) *Repository {
	return &Repository{
		App: a,
	}
}

// NewHandlers sets the global 'Repo' variable to the repository we just created
func NewHandlers(r *Repository) {
	Repo = r
}

// Home is a method of the Repository (notice the 'm *Repository' receiver)
func (m *Repository) Home(w http.ResponseWriter, r *http.Request) {
	// Grab the user's IP address from the request
	remoteIP := r.RemoteAddr
	// Store that IP address in the user's session memory labeled "remote_ip"
	m.App.Session.Put(r.Context(), "remote_ip", remoteIP)

	// Render the home page and pass in an empty TemplateData object
	render.RenderTemplate(w, "home.page.tmpl", &models.TemplateData{})
}

// About is the handler for the about page
func (m *Repository) About(w http.ResponseWriter, r *http.Request) {
	// Create a map to hold string data to send to the HTML template
	stringMap := make(map[string]string)
	stringMap["test"] = "Hello, again"

	// Try to retrieve the "remote_ip" we stored in the Home handler from the session
	remoteIP := m.App.Session.GetString(r.Context(), "remote_ip")
	// Put that IP into the map so we can display it on the page
	stringMap["remote_ip"] = remoteIP

	// Render the about page, passing in the map we just built
	render.RenderTemplate(w, "about.page.tmpl", &models.TemplateData{
		StringMap: stringMap,
	})
}
