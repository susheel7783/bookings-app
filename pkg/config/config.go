package config // Defines the config package name

import (
	"html/template" // Standard library for pre-parsed HTML templates
	"log"           // Standard library for creating custom loggers

	"github.com/alexedwards/scs/v2" // External package for session management
)

// AppConfig is a custom data structure (struct) that holds application-wide settings
type AppConfig struct {
	// UseCache: set to true if you want to use the pre-loaded template cache;
	// set to false during development so you can see HTML changes without restarting
	UseCache bool

	// TemplateCache: a 'map' (dictionary) where the key is the filename (string)
	// and the value is the actual parsed template object
	TemplateCache map[string]*template.Template

	// InfoLog: holds a custom logger so you can print structured information to the console
	InfoLog *log.Logger

	// InProduction: a toggle (true/false) to change app behavior
	// based on whether it's running on your laptop or a live server
	InProduction bool

	// Session: provides access to the session manager so your app
	// can "remember" users as they move from page to page
	Session *scs.SessionManager
}
