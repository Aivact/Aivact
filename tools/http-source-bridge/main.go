// http-source-bridge demonstrates a fixed, read-only JSON observation endpoint.
// It serves synthetic file-backed products, not a native database connector.
package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxBytes = 5_000_000
const maxRows = 10_000

type product struct {
	ID    string `json:"id"`
	Price string `json:"price"`
	Name  string `json:"name"`
}

// A real adapter replaces this function with a fixed, bounded, consistent read
// using a SELECT-only identity. It must fail if the complete set is unavailable.
func readProducts(path string) ([]product, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("not a regular snapshot")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || len(b) > maxBytes {
		return nil, errors.New("snapshot exceeds limit")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	var rows []product
	if err = dec.Decode(&rows); err != nil {
		return nil, err
	}
	var extra any
	if dec.Decode(&extra) != io.EOF || rows == nil || len(rows) > maxRows {
		return nil, errors.New("invalid complete snapshot")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row.ID == "" || row.Price == "" || row.Name == "" || seen[row.ID] {
			return nil, errors.New("invalid product")
		}
		seen[row.ID] = true
	}
	return rows, nil
}

func bridge(path, token string) http.Handler {
	expected := sha256.Sum256([]byte("Bearer " + token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path != "/verification/products" {
			http.NotFound(w, r)
			return
		}
		got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare(got[:], expected[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "read-only endpoint", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.RawQuery != "" || r.URL.ForceQuery || r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			http.Error(w, "parameters and request bodies are not accepted", http.StatusBadRequest)
			return
		}
		rows, err := readProducts(path)
		if err != nil {
			http.Error(w, "complete observation unavailable", http.StatusServiceUnavailable)
			return
		}
		// Buffer the entire response before sending headers; never emit a successful
		// partial array after a database cursor or serialization error.
		body, err := json.Marshal(rows)
		if err != nil || len(body) > maxBytes {
			http.Error(w, "complete observation unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
}

func main() {
	data := flag.String("data", "", "absolute path to synthetic products JSON snapshot (required)")
	tokenFile := flag.String("token-file", "", "path to a private file containing a bearer token of at least 32 bytes (required)")
	listen := flag.String("listen", "127.0.0.1:8875", "literal loopback IP and port; put HTTPS ingress in front for remote access")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: http-source-bridge --data /path/products.json --token-file /private/token\nRead-only synthetic example. GET /verification/products. No write routes or arbitrary queries.")
		flag.PrintDefaults()
	}
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	ip := net.ParseIP(host)
	if err != nil || ip == nil || !ip.IsLoopback() || *data == "" || *tokenFile == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	b, err := os.ReadFile(*tokenFile)
	token := strings.TrimSpace(string(b))
	if err != nil || len(token) < 32 || len(token) > 4096 || strings.ContainsAny(token, "\r\n \t") {
		log.Fatal("a private token file with 32–4096 non-whitespace bytes is required")
	}
	if _, err = readProducts(*data); err != nil {
		log.Fatal("synthetic source is unavailable or invalid")
	}
	server := &http.Server{Addr: *listen, Handler: bridge(*data, token), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Printf("synthetic read-only bridge listening at %s", *listen)
	log.Fatal(server.ListenAndServe())
}
