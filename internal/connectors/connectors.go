// Package connectors reads bounded observations from operator-approved sources.
package connectors

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"
)

const MaxBytes = 5_000_000
const MaxRows = 10_000

var ErrObservation = errors.New("Source could not be observed safely")
var ErrLimit = errors.New("Source exceeds observation limits")

type Source map[string]any

func (s Source) String(k string) string { v, _ := s[k].(string); return v }

func Read(ctx context.Context, root string, s Source) ([]any, error) {
	return read(ctx, root, s, false)
}

// ReadRecords accepts a structurally valid empty observation for explicit record operations.
func ReadRecords(ctx context.Context, root string, s Source) ([]any, error) {
	return read(ctx, root, s, true)
}

func read(ctx context.Context, root string, s Source, allowEmpty bool) ([]any, error) {
	if e := ctx.Err(); e != nil {
		return nil, ErrObservation
	}
	var rows []any
	var e error
	switch s.String("kind") {
	case "csv":
		rows, e = readCSV(root, s)
	case "sqlite":
		rows, e = readSQLite(ctx, root, s)
	case "postgres":
		rows, e = readPostgres(ctx, s)
	case "mysql", "mariadb":
		rows, e = readMySQL(ctx, root, s)
	case "sqlserver":
		rows, e = readSQLServer(ctx, s)
	case "mongodb":
		rows, e = readMongoDB(ctx, s)
	case "http":
		rows, e = readHTTP(ctx, root, s)
	default:
		return nil, ErrObservation
	}
	if e != nil {
		return nil, e
	}
	if len(rows) == 0 && !allowEmpty {
		return nil, ErrObservation
	}
	if len(rows) > MaxRows {
		return nil, ErrLimit
	}
	for _, r := range rows {
		if _, ok := r.(map[string]any); !ok {
			return nil, ErrObservation
		}
	}
	if rows == nil {
		rows = []any{}
	}
	b, e := jsonutil.Canonical(rows)
	if e != nil {
		return nil, ErrObservation
	}
	if len(b) > MaxBytes {
		return nil, ErrLimit
	}
	v, e := jsonutil.Decode(b)
	if e != nil {
		return nil, ErrObservation
	}
	return selectRecords(v.([]any), s)
}

func readCSV(root string, s Source) ([]any, error) {
	b, e := storage.Read(root, s.String("path"), MaxBytes)
	if e != nil {
		return nil, ErrObservation
	}
	if !utf8.Valid(b) {
		return nil, ErrObservation
	}
	r := csv.NewReader(strings.NewReader(preserveQuotedCR(strings.TrimPrefix(string(b), "\ufeff"))))
	r.FieldsPerRecord = -1
	header, e := r.Read()
	if e != nil {
		return nil, ErrObservation
	}
	seen := map[string]bool{}
	for i := range header {
		header[i] = restoreCR.Replace(header[i])
	}
	for _, h := range header {
		if h == "" || seen[h] {
			return nil, ErrObservation
		}
		seen[h] = true
	}
	rows := []any{}
	for {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil || len(v) != len(header) {
			return nil, ErrObservation
		}
		row := map[string]any{}
		for i, k := range header {
			row[k] = restoreCR.Replace(v[i])
		}
		rows = append(rows, row)
		if len(rows) > MaxRows {
			return nil, ErrLimit
		}
	}
	return rows, nil
}

var restoreCR = strings.NewReplacer("\x00r", "\r", "\x00\x00", "\x00")

// encoding/csv normalizes embedded CRLF inside quoted fields. Shield carriage
// returns there so a newline change remains observable; syntax validation stays
// with encoding/csv. Escape literal NULs to make the shielding collision-free.
func preserveQuotedCR(s string) string {
	var b strings.Builder
	quoted, start := false, true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == 0 {
			b.WriteString("\x00\x00")
			start = false
			continue
		}
		if quoted {
			if c == '\r' {
				b.WriteString("\x00r")
				continue
			}
			if c == '"' {
				if i+1 < len(s) && s[i+1] == '"' {
					b.WriteString(`""`)
					i++
					continue
				}
				quoted = false
			}
		} else if c == '"' && start {
			quoted = true
			start = false
		} else if c == ',' || c == '\n' {
			start = true
		} else {
			start = false
		}
		b.WriteByte(c)
	}
	return b.String()
}

func readHTTP(ctx context.Context, root string, s Source) ([]any, error) {
	u, e := url.Parse(s.String("url"))
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, ErrObservation
	}
	loop := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	allow, _ := s["allow_loopback_http"].(bool)
	if u.Scheme != "https" && !(u.Scheme == "http" && loop && allow) {
		return nil, ErrObservation
	}
	timeout := 5 * time.Second
	if n, ok := s["timeout_seconds"].(json.Number); ok {
		f, e := n.Float64()
		if e != nil || f < .05 || f > 30 {
			return nil, ErrObservation
		}
		timeout = time.Duration(f * float64(time.Second))
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if s.String("ca_file") != "" {
		b, e := storage.Read(root, s.String("ca_file"), MaxBytes)
		if e != nil {
			return nil, ErrObservation
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(b) {
			return nil, ErrObservation
		}
		tlsConfig.RootCAs = pool
	}
	tr := &http.Transport{Proxy: nil, TLSClientConfig: tlsConfig, DisableCompression: true, MaxResponseHeaderBytes: 64 << 10, DialContext: (&net.Dialer{Timeout: timeout}).DialContext, TLSHandshakeTimeout: timeout, ResponseHeaderTimeout: timeout}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr, Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return nil, ErrObservation
	}
	req.Header.Set("Accept", "application/json")
	if env := s.String("token_env"); env != "" {
		token := os.Getenv(env)
		if token == "" {
			return nil, ErrObservation
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := c.Do(req)
	if e != nil {
		return nil, ErrObservation
	}
	defer resp.Body.Close()
	_, link := resp.Header["Link"]
	_, partial := resp.Header["Content-Range"]
	media, _, e := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if e != nil || media != "application/json" || resp.StatusCode != 200 || link || partial || resp.Header.Get("Content-Encoding") != "" {
		return nil, ErrObservation
	}
	if resp.ContentLength > MaxBytes {
		return nil, ErrLimit
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if e != nil {
		return nil, ErrObservation
	}
	if len(b) > MaxBytes {
		return nil, ErrLimit
	}
	v, e := jsonutil.Decode(b)
	if e != nil {
		return nil, ErrObservation
	}
	rows, ok := v.([]any)
	if !ok {
		return nil, ErrObservation
	}
	return rows, nil
}
