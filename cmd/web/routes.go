package main // Part of the main execution package

import (
	"net/http" // Standard library for handling HTTP web traffic

	"github.com/go-chi/chi"               // External router (faster and more powerful than standard Go)
	"github.com/go-chi/chi/middleware"    // Pre-built tools for things like error recovery
	"github.com/susheel7783/pkg/config"   // Access to your global app configuration
	"github.com/susheel7783/pkg/handlers" // Access to your Home and About logic
)

// routes creates a "mux" (multiplexer) which maps URLs to specific Go functions
func routes(app *config.AppConfig) http.Handler {
	// Initialize a new router from the chi package
	//pat and chi used for routing and handling HTTP requests in a more efficient way than the standard library
	mux := chi.NewRouter()

	// Middleware: Automatically recovers from "panics" (crashes) so the whole server doesn't go down
	mux.Use(middleware.Recoverer)

	// Middleware: Your custom CSRF protection (prevents cross-site request forgery)
	mux.Use(NoSurf)

	// Middleware: Loads and saves the session data for every single request
	mux.Use(SessionLoad)

	// Routing: When a user visits the root "/", trigger the Home function in your repository
	mux.Get("/", handlers.Repo.Home)

	// Routing: When a user visits "/about", trigger the About function
	mux.Get("/about", handlers.Repo.About)

	// Return the completed router to be used by the server in main.go
	return mux
}
