package main

import (
	_ "bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	_ "net/url"
	"os"
	"strings"
	"time"

	"github.com/elazarl/goproxy"
)

type TrafficLog struct {
	Timestamp    time.Time         `json:"timestamp"`
	Method       string            `json:"method"`
	URL          string            `json:"url"`
	Host         string            `json:"host"`
	Headers      map[string]string `json:"headers"`
	RequestBody  string            `json:"request_body,omitempty"`
	StatusCode   int               `json:"status_code,omitempty"`
	ResponseBody string            `json:"response_body,omitempty"`
	IsHTTPS      bool              `json:"is_https"`
}

type ProxyCapture struct {
	proxy      *goproxy.ProxyHttpServer
	port       string
	logFile    *os.File
	targetHost string
	targetPort string
}

func NewProxyCapture(port, targetHost, targetPort string) *ProxyCapture {
	proxy := goproxy.NewProxyHttpServer()
	proxy.Verbose = false // We'll handle our own logging

	// Create log file
	logFile, err := os.OpenFile("traffic.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Failed to create log file:", err)
	}

	pc := &ProxyCapture{
		proxy:      proxy,
		port:       port,
		logFile:    logFile,
		targetHost: targetHost,
		targetPort: targetPort,
	}

	pc.setupInterceptors()
	return pc
}

func (pc *ProxyCapture) setupInterceptors() {
	// HTTP request interceptor with optional forwarding
	pc.proxy.OnRequest().DoFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		pc.logRequest(req, false)

		// Forward to target if specified
		if pc.targetHost != "" && pc.targetPort != "" {
			req.URL.Host = pc.targetHost + ":" + pc.targetPort
			req.Host = pc.targetHost + ":" + pc.targetPort
		}

		return req, nil
	})

	// HTTP response interceptor
	pc.proxy.OnResponse().DoFunc(func(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
		if resp != nil {
			pc.logResponse(resp, false)
		}
		return resp
	})

	// HTTPS CONNECT interceptor
	pc.proxy.OnRequest().HandleConnect(goproxy.AlwaysMitm)

	// HTTPS request interceptor with optional forwarding
	pc.proxy.OnRequest().DoFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		if req.URL.Scheme == "https" || req.TLS != nil {
			pc.logRequest(req, true)

			// Forward HTTPS requests to target if specified
			if pc.targetHost != "" && pc.targetPort != "" {
				req.URL.Host = pc.targetHost + ":" + pc.targetPort
				req.Host = pc.targetHost + ":" + pc.targetPort
				// For HTTPS forwarding, we might need to change scheme to HTTP if target doesn't support HTTPS
				if req.URL.Scheme == "https" {
					req.URL.Scheme = "http"
				}
			}
		}
		return req, nil
	})

	// HTTPS response interceptor
	pc.proxy.OnResponse().DoFunc(func(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
		if resp != nil && (resp.Request.URL.Scheme == "https" || resp.Request.TLS != nil) {
			pc.logResponse(resp, true)
		}
		return resp
	})
}

func (pc *ProxyCapture) logRequest(req *http.Request, isHTTPS bool) {
	headers := make(map[string]string)
	for name, values := range req.Header {
		headers[name] = strings.Join(values, ", ")
	}

	var body string
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err == nil {
			body = string(bodyBytes)
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}

	trafficLog := TrafficLog{
		Timestamp:   time.Now(),
		Method:      req.Method,
		URL:         req.URL.String(),
		Host:        req.Host,
		Headers:     headers,
		RequestBody: body,
		IsHTTPS:     isHTTPS,
	}

	pc.writeLog(trafficLog)
	pc.printLog("REQUEST", req.Method, req.URL.String(), isHTTPS)
}

func (pc *ProxyCapture) logResponse(resp *http.Response, isHTTPS bool) {
	var body string
	if resp.Body != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err == nil {
			// Only log response body for text content types and limit size
			contentType := resp.Header.Get("Content-Type")
			if strings.Contains(contentType, "text/") || strings.Contains(contentType, "application/json") {
				if len(bodyBytes) < 10000 { // Limit to 10KB
					body = string(bodyBytes)
				}
			}
			resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}

	trafficLog := TrafficLog{
		Timestamp:    time.Now(),
		URL:          resp.Request.URL.String(),
		StatusCode:   resp.StatusCode,
		ResponseBody: body,
		IsHTTPS:      isHTTPS,
	}

	pc.writeLog(trafficLog)
	pc.printLog("RESPONSE", fmt.Sprintf("%d", resp.StatusCode), resp.Request.URL.String(), isHTTPS)
}

func (pc *ProxyCapture) writeLog(log TrafficLog) {
	jsonData, err := json.Marshal(log)
	if err != nil {
		return
	}

	pc.logFile.WriteString(string(jsonData) + "\n")
	pc.logFile.Sync()
}

func (pc *ProxyCapture) printLog(logType, method, url string, isHTTPS bool) {
	scheme := "HTTP"
	if isHTTPS {
		scheme = "HTTPS"
	}

	fmt.Printf("[%s] %s %s %s %s\n",
		time.Now().Format("15:04:05"),
		scheme,
		logType,
		method,
		url)
}

func (pc *ProxyCapture) Start() error {
	// Generate self-signed certificate for HTTPS interception
	cert, err := generateSelfSignedCert()
	if err != nil {
		log.Printf("Warning: Failed to generate certificate: %v", err)
		log.Printf("HTTPS interception will not work properly")
	} else {
		pc.proxy.Tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
		goproxy.GoproxyCa = cert
		goproxy.OkConnect = &goproxy.ConnectAction{Action: goproxy.ConnectAccept, TLSConfig: goproxy.TLSConfigFromCA(&cert)}
		goproxy.MitmConnect = &goproxy.ConnectAction{Action: goproxy.ConnectMitm, TLSConfig: goproxy.TLSConfigFromCA(&cert)}
		goproxy.HTTPMitmConnect = &goproxy.ConnectAction{Action: goproxy.ConnectHTTPMitm, TLSConfig: goproxy.TLSConfigFromCA(&cert)}
		goproxy.RejectConnect = &goproxy.ConnectAction{Action: goproxy.ConnectReject, TLSConfig: goproxy.TLSConfigFromCA(&cert)}
	}

	log.Printf("Starting proxy server on port %s", pc.port)
	return http.ListenAndServe(":"+pc.port, pc.proxy)
}

func (pc *ProxyCapture) Close() {
	if pc.logFile != nil {
		pc.logFile.Close()
	}
}
