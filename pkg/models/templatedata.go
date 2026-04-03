package models // Part of the models package, which stores your data structures

// TemplateData is a "container" that holds all the data we want to send to a web page
type TemplateData struct {
	// StringMap: A dictionary for simple text data (e.g., {"title": "Home Page"})
	StringMap map[string]string

	// IntMap: A dictionary for whole numbers (e.g., {"user_id": 42})
	IntMap map[string]int

	// FloatMap: A dictionary for decimal numbers (e.g., {"price": 19.99})
	FloatMap map[string]float32

	// Data: The "everything" map. 'interface{}' means it can hold ANY type of data
	// (structs, slices, objects) that doesn't fit in the maps above.
	Data map[string]interface{}

	// CSRFToken: A security string required for every HTML form to prevent hacking
	CSRFToken string

	// Flash: A "Success" message that appears once (e.g., "Logged in successfully!")
	Flash string

	// Warning: A message to alert the user (e.g., "Your password expires soon")
	Warning string

	// Error: A message to show when something goes wrong (e.g., "Invalid email")
	Error string
}
