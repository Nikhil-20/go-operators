package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	mode := os.Getenv("APP_MODE")

	if mode == "server" {
		runUdmServer()
	} else {
		runAusfClient()
	}
}

func runUdmServer() {

	hostname, _ := os.Hostname()

	mux := http.NewServeMux()

	mux.HandleFunc("/nudm-ueau/", func(w http.ResponseWriter, r *http.Request) {
		resp := fmt.Sprintf("Handeled by UDM Pod: %s | Protocol: %s | Path: %s\n", hostname, r.Proto, r.URL.Path)

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(resp))
	})

	server := &http.Server{
		Addr:    ":8443",
		Handler: mux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	log.Printf("UDM HTTP/2 Server starting on :8443 (Pod: %s)...", hostname)
	log.Fatal(server.ListenAndServeTLS("/certs/tls.crt", "/certs/tls.key"))

}

func runAusfClient() {
	cacert, err := os.ReadFile("/certs/ca.crt")

	if err != nil {
		log.Fatalf("Failed to read ca.crt: %v", err)
	}

	caPool := x509.NewCertPool()

	//caPool.AppendCertsFromPEM(cacert)
	caPool.AppendCertsFromPEM(cacert)

	gatewayHost := "signaling-5g-example-frontend.apps.ocp4cppperf.c4lab.local"
	// Rewritten TCP Destination (routes directly to istio-fe-5g Service on port 443)
	istioServiceAddr := "istio-fe-5g.example-frontend.svc.cluster.local:443"

	transport := &http.Transport{

		ForceAttemptHTTP2: true,

		TLSClientConfig: &tls.Config{
			RootCAs:    caPool,
			ServerName: gatewayHost,
		},

		// Custom DialContext mimics OkHttp's "destination-rewrite-rules"
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{Timeout: 5 * time.Second}
			return dialer.DialContext(ctx, network, istioServiceAddr)
		},
	}

	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}

	// Send 6 concurrent HTTP/2 requests over the SAME single TLS connection
	var wg sync.WaitGroup
	for i := 1; i <= 6; i++ {
		wg.Add(1)
		go func(reqId int) {
			defer wg.Done()
			url := fmt.Sprintf("https://%s/nudm-ueau/v1/auth-ctx-%d", gatewayHost, reqId)
			resp, err := client.Get(url)
			if err != nil {
				log.Printf("[Req %d] Error: %v", reqId, err)
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("[Req %d] %s", reqId, string(body))
		}(i)
	}
	wg.Wait()
}
