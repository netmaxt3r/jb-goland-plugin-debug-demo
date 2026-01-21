package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"plugin"
	"syscall"
	"time"

	"github.com/netmaxt3r/gplugin/api"
)

func main() {
	// Load the plugin library
	plug, err := plugin.Open("sample-plugin.so")
	if err != nil {
		log.Fatalf("failed to open plugin: %v", err)
	}

	// Lookup the "New" symbol
	symNew, err := plug.Lookup("New")
	if err != nil {
		log.Fatalf("plugin does not export 'New': %v", err)
	}

	// Assert the symbol is the expected function type
	newFunc, ok := symNew.(func() api.Plugin)
	if !ok {
		log.Fatalf("plugin 'New' symbol is not of type func() api.Plugin")
	}

	// Create the plugin instance
	p := newFunc()
	fmt.Printf("Loaded plugin: %s\n", p.Name())

	mux := http.NewServeMux()
	mux.HandleFunc("/run", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Received /run request")
		p.Run()
		fmt.Fprintf(w, "Plugin %s executed\n", p.Name())
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Channel to listen for interrupt signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Println("Server starting on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Block until a signal is received
	<-stop
	fmt.Println("\nShutting down server...")

	// Create a deadline to wait for existing requests to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server exited")
}
