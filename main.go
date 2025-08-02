package main

import (
	"caching-proxy/cache"
	"caching-proxy/proxy"
	"flag"
	"fmt"
	"os"
)

func main() {
	port := flag.Int("port", 0, "Port for the proxy server")
	origin := flag.String("origin", "", "Origin server URL")
	clearCache := flag.Bool("clear-cache", false, "Clear the cache")

	flag.Parse()

	if *clearCache {
		cache.ClearCache()
		fmt.Println("Cache cleared.")
		return
	}

	if *port == 0 || *origin == "" {
		fmt.Println("Usage: caching-proxy --port <port> --origin <url>")
		os.Exit(1)
	}

	proxy.StartProxy(*port, *origin)
}
