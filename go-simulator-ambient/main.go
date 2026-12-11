package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	if os.Getenv("APP_MODE") == "client" {
		runAusfClientAmbient()
	} else {
		runUdmServerAmbient()
	}
}

// 1. UDM Backend Server (Plain HTTP/2 h2c on :8080 — ztunnel encrypts it automatically!)
func runUdmServerAmbient() {
	hostname, _ := os.Hostname()
	mux := http.NewServeMux()
	mux.HandleFunc("/nudm-ueau/", func(w http.ResponseWriter, r *http.Request) {
		resp := fmt.Sprintf("[Ambient Mode] Handled by UDM Pod: %s | Protocol: %s | Path: %s\n", hostname, r.Proto, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(resp))
	})

	h2s := &http2.Server{}
	server := &http.Server{
		Addr:    ":8080",
		Handler: h2c.NewHandler(mux, h2s), // Supports HTTP/2 cleartext (h2c)
	}

	log.Printf("UDM Ambient HTTP/2 Server starting on :8080 (Pod: %s)...", hostname)
	log.Fatal(server.ListenAndServe())
}

// 2. AUSF Client (Direct standard Kubernetes DNS call — zero rewrite rules!)
func runAusfClientAmbient() {
	// Standard HTTP/2 cleartext (h2c) client
	transport := &http2.Transport{
		AllowHTTP: true,
		DialTLS: func(network, addr string, _ *tls.Config) (net.Conn, error) {
			return net.DialTimeout(network, addr, 5*time.Second)
		},
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}

	var wg sync.WaitGroup
	for i := 1; i <= 6; i++ {
		wg.Add(1)
		go func(reqID int) {
			defer wg.Done()
			// Direct internal Kubernetes Service FQDN!
			svcHost := "udm-fe-5g-nudm-ueau.example-frontend.svc.cluster.local:8080"
			url := fmt.Sprintf("http://%s/nudm-ueau/v1/auth-ctx-%d", svcHost, reqID)
			//url := fmt.Sprintf("http://cluster.local", reqID)
			resp, err := client.Get(url)
			if err != nil {
				log.Printf("[Req %d] Error: %v", reqID, err)
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("[Req %d] %s", reqID, string(body))
		}(i)
	}
	wg.Wait()
}
