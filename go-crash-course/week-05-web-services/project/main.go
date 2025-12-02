package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taskapi/handlers"
	"taskapi/middleware"
	"taskapi/store"
)

func main() {
	// Initialize the task store
	taskStore := store.NewMemoryStore()

	// Seed some initial data
	taskStore.Create(store.Task{
		Title:       "Learn Go web services",
		Description: "Complete week 5 of the Go crash course",
		Priority:    "high",
		DueDate:     time.Now().Add(24 * time.Hour),
	})
	taskStore.Create(store.Task{
		Title:       "Build REST API",
		Description: "Implement CRUD operations for tasks",
		Priority:    "high",
		DueDate:     time.Now().Add(48 * time.Hour),
	})
	taskStore.Create(store.Task{
		Title:       "Add middleware",
		Description: "Implement logging and recovery middleware",
		Priority:    "medium",
	})

	// Create handlers
	taskHandler := handlers.NewTaskHandler(taskStore)

	// Create router with middleware
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
	})

	// Task API routes (Go 1.22+ routing patterns)
	mux.HandleFunc("GET /api/tasks", taskHandler.List)
	mux.HandleFunc("POST /api/tasks", taskHandler.Create)
	mux.HandleFunc("GET /api/tasks/{id}", taskHandler.Get)
	mux.HandleFunc("PUT /api/tasks/{id}", taskHandler.Update)
	mux.HandleFunc("DELETE /api/tasks/{id}", taskHandler.Delete)
	mux.HandleFunc("PATCH /api/tasks/{id}/complete", taskHandler.Complete)

	// Apply middleware stack
	handler := middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Logging,
		middleware.Recovery,
		middleware.CORS,
	)

	// Configure server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Task API server starting on http://localhost%s", server.Addr)
		log.Println("   Endpoints:")
		log.Println("   GET    /health              - Health check")
		log.Println("   GET    /api/tasks           - List all tasks")
		log.Println("   POST   /api/tasks           - Create a task")
		log.Println("   GET    /api/tasks/{id}      - Get a task")
		log.Println("   PUT    /api/tasks/{id}      - Update a task")
		log.Println("   DELETE /api/tasks/{id}      - Delete a task")
		log.Println("   PATCH  /api/tasks/{id}/complete - Mark task complete")
		log.Println()

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\n🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server stopped gracefully")
}

