package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sync/atomic"
)

type Config struct {
	ProxyPort string   `json:proxy_port`
	Backends  []string `json:backends`
}

// // Define our list of backend servers
// var serverList = []string{
// 	"http://localhost:8081",
// 	"http://localhost:8082",
// 	"http://localhost:8083",
// }

// currentServerIndex tracks which server to use next.
// We use uint64 for atomic operations.
var currentServerIndex uint64
var serverList []string

func main() {
	config, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	serverList = config.Backends
	// 1. Create the Reverse Proxy
	// We use a custom Director function to handle the load balancing logic.
	proxy := &httputil.ReverseProxy{Director: func(req *http.Request) {
		// Get the next backend URL
		target := getNextBackend()

		// Update the request to point to the selected backend
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.URL.Path, req.URL.RawPath = joinURLPath(target, req.URL)

		// Essential: Update the Host header so the backend accepts it
		req.Host = target.Host

		// Log which server picked up the request
		fmt.Printf("[LoadBalancer] Forwarding to -> %s\n", target.Host)
	}}

	port := config.ProxyPort
	fmt.Printf("Load balancer running on localhost%s\n", port)
	fmt.Printf("Balancing traffic across: %v\n", serverList)

	if err := http.ListenAndServe(port, proxy); err != nil {
		log.Fatal(err)
	}
}

func loadConfig(file string) (Config, error) {
	var config Config

	configFile, err := os.ReadFile(file)
	if err != nil {
		return config, err
	}

	err = json.Unmarshal(configFile, &config)
	return config, err
}

func joinURLPath(target *url.URL, targetQuery *url.URL) (path string, rawpath string) {
	targetPath := target.Path
	if targetPath == "" {
		targetPath = "/"
	}

	joinedPath := targetPath + targetQuery.Path
	return joinedPath, ""
}

func getNextBackend() *url.URL {
	// Atomic add ensures thread safety when multiple requests hit at once
	nextIndex := atomic.AddUint64(&currentServerIndex, 1)
	index := int(nextIndex) % len(serverList)

	targetServerUrl := serverList[index]
	target, err := url.Parse(targetServerUrl)
	if err != nil {
		log.Fatalf("Invalid URL in server list: %s", targetServerUrl)
	}

	return target
}
