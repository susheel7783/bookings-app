package main // Part of the main execution package

import (
	"net/http" // Standard library for handling HTTP web traffic

	"github.com/justinas/nosurf" // External package for CSRF (Cross-Site Request Forgery) protection
)

// NoSurf is a middleware function that adds CSRF protection to all POST requests
func NoSurf(next http.Handler) http.Handler {
	// Create a new CSRF handler that wraps the 'next' handler in the chain
	csrfHandler := nosurf.New(next)

	// Configure the 'Base Cookie' which is used to track the security token
	csrfHandler.SetBaseCookie(http.Cookie{
		HttpOnly: true,                 // Prevents JavaScript from reading the cookie (Security+)
		Path:     "/",                  // The cookie is valid for the entire website
		Secure:   app.InProduction,     // Only send cookie over HTTPS if we are in production
		SameSite: http.SameSiteLaxMode, // Standard security setting to prevent cross-site leaks
	})

	// Return the handler so the next piece of middleware can use it
	return csrfHandler
}

// SessionLoad is a middleware that handles the "Memory" of your application
func SessionLoad(next http.Handler) http.Handler {
	// This tells the session manager to load the session data from the cookie
	// at the start of the request, and save any changes back to the cookie at the end.
	return session.LoadAndSave(next)
}
