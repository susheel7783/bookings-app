package main // Defines this file as the starting point of the executable program

import (
	"fmt"      // Package for formatted I/O (like printing to the terminal)
	"log"      // Package for logging errors and messages
	"net/http" // Package for HTTP client/server implementation
	"time"     // Package for measuring and displaying time

	"github.com/alexedwards/scs/v2"       // External package for managing user sessions
	"github.com/susheel7783/pkg/config"   // Your local package for global app settings
	"github.com/susheel7783/pkg/handlers" // Your local package for request logic
	"github.com/susheel7783/pkg/render"   // Your local package for rendering HTML templates
)

const portNumber = ":8080" // Defines the network port the server will listen on

var app config.AppConfig        // Global variable to hold application-wide configuration
var session *scs.SessionManager // Global variable to manage user session data

// main is the main function where the program execution starts
func main() {
	// change this to true when in production (used for security settings like HTTPS)
	app.InProduction = false

	// set up the session manager
	session = scs.New()
	session.Lifetime = 24 * time.Hour              // Sessions expire after 24 hours
	session.Cookie.Persist = true                  // Keep the cookie even if the browser closes
	session.Cookie.SameSite = http.SameSiteLaxMode // Standard security setting for cookies
	session.Cookie.Secure = app.InProduction       // Only use HTTPS if we are in production mode

	// Store the session manager in the global app config so other packages can use it
	app.Session = session

	// Create a 'cache' of all HTML templates so they don't have to be read from disk every time
	tc, err := render.CreateTemplateCache()
	if err != nil {
		log.Fatal("cannot create template cache") // Stop the app if templates fail to load
	}

	app.TemplateCache = tc // Save the loaded templates into the global config
	app.UseCache = false   // Set to 'false' during development to see HTML changes instantly

	// Initialize the 'Repository' pattern for handlers (links config to handlers)
	repo := handlers.NewRepo(&app)
	handlers.NewHandlers(repo) // Pass the repository back to the handlers package

	// Give the render package access to the global app configuration
	render.NewTemplates(&app)

	// Print a message to the terminal showing the app is starting
	fmt.Println(fmt.Sprintf("Staring application on port %s", portNumber))

	// Define the specific settings for the HTTP server
	srv := &http.Server{
		Addr:    portNumber,   // The port defined earlier (:8080)
		Handler: routes(&app), // The routing logic (from your routes.go file)
	}

	// Start the server and listen for incoming web requests
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err) // If the server fails to start (e.g., port busy), log the error and stop
	}
}
