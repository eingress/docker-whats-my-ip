package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func check(port string) error {
	// Must stay below the HEALTHCHECK timeout in the Dockerfile.
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}
	return nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "10101"
	}
	if err := check(port); err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck failed:", err)
		os.Exit(1)
	}
}
