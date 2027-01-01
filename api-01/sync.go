package main

import (
	"bytes"
	"io"
	"net/http"
	"sync"
)

const maxBodyBytes = 1 << 20

// serialize runs one request at a time, because the handlers share the user
// maps and the level counter. The body is read first, so a slow client does
// not hold the lock while it is still sending.
func serialize(next http.Handler) http.Handler {
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		mu.Lock()
		defer mu.Unlock()
		next.ServeHTTP(w, r)
	})
}
