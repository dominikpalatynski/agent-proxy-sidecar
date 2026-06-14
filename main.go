package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	endpoints := loadEndpointsFromEnv(os.Environ())
	var servers []*http.Server

	for _, endpoint := range endpoints {
		proxyHandler, err := NewProxyHandler(endpoint)
		if err != nil {
			log.Fatalf("Failed to create proxy handler for endpoint %s: %v", endpoint.URL, err)
		}

		server := &http.Server{
			Addr:    ":" + endpoint.Port,
			Handler: proxyHandler,
		}
		servers = append(servers, server)

		go func(ep Endpoint) {
			log.Printf("Starting proxy for %s on port %s\n", ep.URL, ep.Port)
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Failed to start server for endpoint %s: %v", ep.URL, err)
			}
		}(endpoint)
	}
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, server := range servers {
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Failed to shutdown server: %v", err)
		}
	}
	log.Println("All servers shut down gracefully")
}
