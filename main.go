package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	var (
		port       = flag.String("port", "8080", "Proxy server port")
		targetHost = flag.String("target", "", "Target host to forward requests (optional)")
		targetPort = flag.String("target-port", "", "Target port to forward requests (optional)")
		help       = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("Traffic Proxy Capture Tool")
		fmt.Println("Usage:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  # Basic proxy (captures and forwards normally)")
		fmt.Println("  go run . -port 8080")
		fmt.Println("")
		fmt.Println("  # Proxy with target forwarding")
		fmt.Println("  go run . -port 8080 -target 192.168.1.100 -target-port 3000")
		fmt.Println("")
		fmt.Println("Configure your browser/Postman to use HTTP proxy: 127.0.0.1:" + *port)
		return
	}

	capture := NewProxyCapture(*port, *targetHost, *targetPort)
	
	fmt.Printf("🚀 Traffic Proxy Capture Tool\n")
	fmt.Printf("📡 Listening on port: %s\n", *port)
	fmt.Printf("📝 Logs saved to: traffic.log\n")
	fmt.Printf("🔒 HTTPS certificate: cert.pem, key.pem\n")
	
	if *targetHost != "" && *targetPort != "" {
		fmt.Printf("🎯 Forwarding to: %s:%s\n", *targetHost, *targetPort)
	}
	
	fmt.Printf("\n📋 Configure your browser/Postman HTTP proxy:\n")
	fmt.Printf("   Host: 127.0.0.1\n")
	fmt.Printf("   Port: %s\n\n", *port)

	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-c
		fmt.Println("\n🛑 Shutting down proxy server...")
		capture.Close()
		os.Exit(0)
	}()
	
	if err := capture.Start(); err != nil {
		log.Fatal("❌ Failed to start proxy server:", err)
	}
}