package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	defaultPort = "10101"

	// Must stay below Docker's default 10s stop grace period.
	shutdownTimeout = 5 * time.Second
)

func getIP(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("Cf-Connecting-Ip")
	if header == "" {
		http.Error(w, "no Cf-Connecting-Ip header", http.StatusBadRequest)
		return
	}
	ip, err := netip.ParseAddr(header)
	if err != nil || ip.Zone() != "" {
		http.Error(w, "invalid Cf-Connecting-Ip header", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, ip)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// noStore stops intermediaries caching one client's IP and serving it to another.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", getIP)
	mux.HandleFunc("GET /health", health)
	return noStore(mux)
}

func parsePort(value string) (string, error) {
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil || port == 0 {
		return "", fmt.Errorf("invalid PORT %q: must be an integer from 1 to 65535", value)
	}
	return strconv.FormatUint(port, 10), nil
}

func run() error {
	port, err := parsePort(os.Getenv("PORT"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", server.Addr)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}
	stop() // a second signal terminates immediately

	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Print("stopped")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
