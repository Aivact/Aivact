package connectors

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"math"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Aivact/Aivact/internal/jsonutil"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// mongoOptions deliberately admits a small URI option set. File-based TLS,
// insecure verification, proxies and alternate authentication helpers are not
// accepted through connection strings.
func mongoOptions(s Source) (*options.ClientOptions, error) {
	raw := os.Getenv(s.String("uri_env"))
	u, e := url.Parse(raw)
	if e != nil || (u.Scheme != "mongodb" && u.Scheme != "mongodb+srv") || u.Host == "" || u.Fragment != "" {
		return nil, ErrObservation
	}
	q, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return nil, ErrObservation
	}
	for k, values := range q {
		if len(values) != 1 {
			return nil, ErrObservation
		}
		switch strings.ToLower(k) {
		case "authsource", "replicaset", "directconnection":
		default:
			return nil, ErrObservation
		}
	}
	local, _ := s["allow_loopback_insecure"].(bool)
	if local {
		if u.Scheme != "mongodb" {
			return nil, ErrObservation
		}
		for _, host := range strings.Split(u.Host, ",") {
			h, _, err := net.SplitHostPort(host)
			if err != nil {
				h = host
			}
			ip := net.ParseIP(strings.Trim(h, "[]"))
			if ip == nil || !ip.IsLoopback() {
				return nil, ErrObservation
			}
		}
	}
	opts := options.Client().ApplyURI(raw).SetServerSelectionTimeout(5 * time.Second).SetConnectTimeout(5 * time.Second).SetTimeout(10 * time.Second).SetMaxPoolSize(1).SetRetryReads(false).SetRetryWrites(false).SetReadPreference(readpref.Primary())
	if !local {
		opts.SetTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12})
	} else {
		opts.SetDirect(true)
	}
	if opts.Validate() != nil {
		return nil, ErrObservation
	}
	return opts, nil
}

func readMongoDB(ctx context.Context, s Source) ([]any, error) {
	opts, e := mongoOptions(s)
	if e != nil {
		return nil, e
	}
	columns, ok := s["columns"].([]any)
	if !ok || len(columns) == 0 || s.String("database") == "" || s.String("collection") == "" {
		return nil, ErrObservation
	}
	projection := bson.D{{Key: "_id", Value: 0}}
	seen := map[string]bool{}
	for _, v := range columns {
		name, ok := v.(string)
		if !ok || name == "" || strings.ContainsAny(name, ".$\x00") || seen[name] {
			return nil, ErrObservation
		}
		seen[name] = true
		if name == "_id" {
			projection[0].Value = 1
		} else {
			projection = append(projection, bson.E{Key: name, Value: 1})
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, e := mongo.Connect(opts)
	if e != nil {
		return nil, ErrObservation
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = client.Disconnect(c)
	}()
	session, e := client.StartSession(options.Session().SetSnapshot(true))
	if e != nil {
		return nil, ErrObservation
	}
	defer session.EndSession(ctx)
	ctx = mongo.NewSessionContext(ctx, session)
	cursor, e := client.Database(s.String("database")).Collection(s.String("collection")).Find(ctx, bson.D{}, options.Find().SetProjection(projection).SetLimit(MaxRows+1).SetBatchSize(100))
	if e != nil {
		return nil, ErrObservation
	}
	defer cursor.Close(ctx)
	rows := []any{}
	total := 0
	for cursor.Next(ctx) {
		if len(rows) >= MaxRows {
			return nil, ErrLimit
		}
		if len(cursor.Current) > MaxBytes {
			return nil, ErrLimit
		}
		var doc bson.D
		if cursor.Decode(&doc) != nil {
			return nil, ErrObservation
		}
		value, e := mongoJSON(doc, 0)
		if e != nil {
			return nil, e
		}
		b, e := jsonutil.Canonical(value)
		if e != nil {
			return nil, ErrObservation
		}
		total += len(b) + 1
		if total+2 > MaxBytes {
			return nil, ErrLimit
		}
		rows = append(rows, value)
	}
	if cursor.Err() != nil {
		return nil, ErrObservation
	}
	return rows, nil
}

// Preserve numbers as JSON numbers; do not silently stringify BSON-specific
// types or erase duplicate document keys. Depth is bounded independently of BSON.
func mongoJSON(v any, depth int) (any, error) {
	if depth > 64 {
		return nil, ErrObservation
	}
	switch x := v.(type) {
	case nil, string, bool:
		return x, nil
	case int32:
		return json.Number(strconv.FormatInt(int64(x), 10)), nil
	case int64:
		return json.Number(strconv.FormatInt(x, 10)), nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, ErrObservation
		}
		b, _ := json.Marshal(x)
		return json.Number(b), nil
	case bson.D:
		out := map[string]any{}
		for _, el := range x {
			if _, exists := out[el.Key]; exists {
				return nil, ErrObservation
			}
			converted, e := mongoJSON(el.Value, depth+1)
			if e != nil {
				return nil, e
			}
			out[el.Key] = converted
		}
		return out, nil
	case bson.A:
		out := make([]any, len(x))
		for i, v := range x {
			converted, e := mongoJSON(v, depth+1)
			if e != nil {
				return nil, e
			}
			out[i] = converted
		}
		return out, nil
	default:
		return nil, ErrObservation
	}
}
