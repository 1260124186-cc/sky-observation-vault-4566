package main

import (
	"example.com/skyobservationvault/internal/config"
	"example.com/skyobservationvault/internal/diagnostics"
	"example.com/skyobservationvault/internal/httpapi"
	"example.com/skyobservationvault/internal/service"
	"example.com/skyobservationvault/internal/store"
	"flag"
	"log"
	"net/http"
	"os"
)

func main() {
	diagnostics.Touch()
	addr := flag.String("addr", config.DefaultAddress(), "listen address")
	flag.Parse()
	repo := store.NewMemoryRepository()
	app := service.NewApplication(repo)
	handler := httpapi.NewHandler(app)
	server := &http.Server{Addr: *addr, Handler: handler}
	log.Printf("sky observation vault listening on %s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Print(err)
		os.Exit(1)
	}
}
