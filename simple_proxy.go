package main

import (
	_ "bufio"
	_ "crypto/rand"
	_ "crypto/rsa"
	_ "crypto/tls"
	_ "crypto/x509"
	_ "crypto/x509/pkix"
	_ "encoding/pem"
	"fmt"
	"io"
	"log"
	_ "math/big"
	"net"
	"net/http"
	_ "net/url"
	"os"
	"strings"
	"time"
)

type SimpleProxy struct {
	port       string
	targetHost string
	targetPort string
	logFile    *os.File
}

func NewSimpleProxy(port, targetHost, targetPort string) *SimpleProxy {
	logFile, err := os.OpenFile("traffic.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Failed to create log file:", err)
	}

	return &SimpleProxy{
		port:       port,
		targetHost: targetHost,
		targetPort: targetPort,
		logFile:    logFile,
	}
}

func (sp *SimpleProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Log request
	sp.logRequest(r)

	// Handle HTTP CONNECT for HTTPS
	if r.Method == "CONNECT" {
		sp.handleConnect(w, r)
		return
	}

	// Forward HTTP request
	sp.forwardHTTPRequest(w, r)
}

func (sp *SimpleProxy) handleConnect(w http.ResponseWriter, r *http.Request) {
	// For HTTPS CONNECT, establish tunnel
	targetConn, err := net.Dial("tcp", r.Host)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer targetConn.Close()

	w.WriteHeader(http.StatusOK)
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer clientConn.Close()

	// Relay data between client and target
	go io.Copy(targetConn, clientConn)
	io.Copy(clientConn, targetConn)
}

func (sp *SimpleProxy) forwardHTTPRequest(w http.ResponseWriter, r *http.Request) {
	// Modify target if specified
	if sp.targetHost != "" && sp.targetPort != "" {
		r.URL.Host = sp.targetHost + ":" + sp.targetPort
		r.URL.Scheme = "http"
	}

	// Create new request to target
	targetURL := r.URL.String()
	if !strings.HasPrefix(targetURL, "http") {
		targetURL = "http://" + r.Host + r.URL.Path
		if r.URL.RawQuery != "" {
			targetURL += "?" + r.URL.RawQuery
		}
	}

	req, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy headers
	for name, values := range r.Header {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	// Send request
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	// Copy response body and log
	body, _ := io.ReadAll(resp.Body)
	w.Write(body)

	sp.logResponse(resp, string(body))
}

func (sp *SimpleProxy) logRequest(r *http.Request) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] REQUEST %s %s %s\n", timestamp, r.Method, r.URL.String(), r.RemoteAddr)

	fmt.Print(logLine)
	sp.logFile.WriteString(logLine)
	sp.logFile.Sync()
}

func (sp *SimpleProxy) logResponse(resp *http.Response, body string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] RESPONSE %d %s\n", timestamp, resp.StatusCode, resp.Request.URL.String())

	fmt.Print(logLine)
	sp.logFile.WriteString(logLine)
	sp.logFile.Sync()
}

func (sp *SimpleProxy) Start() error {
	fmt.Printf("🚀 Simple Traffic Proxy\n")
	fmt.Printf("📡 Listening on port: %s\n", sp.port)
	fmt.Printf("📝 Logs saved to: traffic.log\n")

	if sp.targetHost != "" && sp.targetPort != "" {
		fmt.Printf("🎯 Forwarding to: %s:%s\n", sp.targetHost, sp.targetPort)
	}

	fmt.Printf("\n📋 Configure your browser/Postman HTTP proxy:\n")
	fmt.Printf("   Host: 127.0.0.1\n")
	fmt.Printf("   Port: %s\n\n", sp.port)

	return http.ListenAndServe(":"+sp.port, sp)
}

func (sp *SimpleProxy) Close() {
	if sp.logFile != nil {
		sp.logFile.Close()
	}
}

