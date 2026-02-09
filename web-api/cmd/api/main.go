package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
	"math/rand"
)

// ----- Handlers -----

// GET /
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

// GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

// GET /about
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Dayne Moore")) // replace with your actual name
}

// GET /time
func timeHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format(time.RFC1123)
	w.Write([]byte(fmt.Sprintf("Current server time: %s", currentTime)))
}

func main() {
	// Create a router (ServeMux)
	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/about", aboutHandler)
	mux.HandleFunc("/time", timeHandler)

	// Start the server
	port := ":4000"
	log.Printf("Starting server on port %s", port)
	err := http.ListenAndServe(port, mux)
	log.Fatal(err)
}

func greetingHandler(w http.ResponseWriter, r *http.Request) {
	// A list of greetings
	greetings := []string{
		"Hello!",
		"Hi there!",
		"Welcome to the Shapes API!",
	}

	// Turn on randomness using the current time
	rand.Seed(time.Now().UnixNano())

	// Pick a random number based on how many greetings exist
	randomIndex := rand.Intn(len(greetings))

	// Send the greeting back to the user
	w.Write([]byte(greetings[randomIndex]))
}

