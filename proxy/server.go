package proxy

import (
	"caching-proxy/cache"
	"fmt"
	"io"
	"log"
	"net/http"
)

func StartProxy(port int, origin string) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path + "?" + r.URL.RawQuery

		// Check cache
		if data, found := cache.Get(path); found {
			w.Header().Set("X-Cache", "HIT")
			w.Write(data)
			return
		}

		// Forward to origin
		resp, err := http.Get(origin + path)
		if err != nil {
			http.Error(w, "Error contacting origin server", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Error reading origin response", http.StatusInternalServerError)
			return
		}

		// Copy headers from origin
		for key, vals := range resp.Header {
			for _, val := range vals {
				w.Header().Add(key, val)
			}
		}
		w.Header().Set("X-Cache", "MISS")
		w.WriteHeader(resp.StatusCode)
		w.Write(body)

		// Save to cache
		cache.Set(path, body)
	})

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Proxy running on http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
