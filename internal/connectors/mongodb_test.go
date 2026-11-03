package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"math"
	"os"
	"testing"
	"time"
)

func TestMongoJSON(t *testing.T) {
	v, e := mongoJSON(bson.D{{Key: "id", Value: "A"}, {Key: "count", Value: int64(9007199254740993)}, {Key: "nested", Value: bson.A{true, bson.D{{Key: "x", Value: nil}}}}}, 0)
	if e != nil || v.(map[string]any)["count"] != json.Number("9007199254740993") {
		t.Fatalf("conversion: %v %v", v, e)
	}
	for _, v := range []any{bson.NewObjectID(), bson.DateTime(1), bson.Binary{Data: []byte{1}}, math.NaN(), math.Inf(1), bson.D{{Key: "x", Value: "one"}, {Key: "x", Value: "two"}}} {
		if _, e := mongoJSON(v, 0); e == nil {
			t.Errorf("accepted unsupported %T", v)
		}
	}
	if _, e := mongoJSON(nil, 65); e == nil {
		t.Fatal("accepted excessive depth")
	}
}
func TestMongoURI(t *testing.T) {
	s := Source{"uri_env": "AIVACT_TEST_MONGO_URI"}
	for _, uri := range []string{"", "http://localhost", "mongodb://host/?tlsInsecure=true", "mongodb://host/?tls=false", "mongodb://host/?authSource=a&authSource=b", "mongodb://host/?tlsCAFile=/tmp/a"} {
		t.Setenv("AIVACT_TEST_MONGO_URI", uri)
		if _, e := mongoOptions(s); e == nil {
			t.Errorf("accepted unsafe URI")
		}
	}
	t.Setenv("AIVACT_TEST_MONGO_URI", "mongodb://example.test/?authSource=admin")
	o, e := mongoOptions(s)
	if e != nil || o.TLSConfig == nil || o.TLSConfig.InsecureSkipVerify {
		t.Fatal("TLS defaults")
	}
	s["allow_loopback_insecure"] = true
	for _, uri := range []string{"mongodb://example.test", "mongodb://localhost", "mongodb+srv://127.0.0.1"} {
		t.Setenv("AIVACT_TEST_MONGO_URI", uri)
		if _, e := mongoOptions(s); e == nil {
			t.Fatal("accepted nonnumeric loopback")
		}
	}
	t.Setenv("AIVACT_TEST_MONGO_URI", "mongodb://127.0.0.1:27017/?replicaSet=rs0")
	if _, e := mongoOptions(s); e != nil {
		t.Fatal(e)
	}
}
func TestMongoIntegration(t *testing.T) {
	if os.Getenv("AIVACT_TEST_MONGO_URI") == "" {
		t.Skip("set AIVACT_TEST_MONGO_URI to disposable MongoDB replica set")
	}
	s := Source{"uri_env": "AIVACT_TEST_MONGO_URI", "database": "aivact_lab", "collection": "products", "columns": []any{"id", "price", "name"}, "allow_loopback_insecure": true}
	rows, e := readMongoDB(context.Background(), s)
	if e != nil || len(rows) != 2 {
		t.Fatalf("snapshot rows=%d err=%v", len(rows), e)
	}
	s["columns"] = []any{"id", "id"}
	if _, e := readMongoDB(context.Background(), s); e == nil {
		t.Fatal("duplicate projection accepted")
	}
	s["columns"] = []any{"_id"}
	if _, e := readMongoDB(context.Background(), s); e == nil {
		t.Fatal("ObjectID should fail closed")
	}
	s["columns"] = []any{"id", "price"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := readMongoDB(ctx, s); e == nil {
		t.Fatal("cancelled read succeeded")
	}
}

// Mutating conformance fixtures require a second explicit opt-in and only use
// a uniquely named collection in the disposable aivact_lab database.
func TestMongoBoundsIntegration(t *testing.T) {
	if os.Getenv("AIVACT_TEST_MONGO_URI") == "" || os.Getenv("AIVACT_TEST_MONGO_WRITES") != "1" {
		t.Skip("requires disposable writable replica set and AIVACT_TEST_MONGO_WRITES=1")
	}
	s := Source{"uri_env": "AIVACT_TEST_MONGO_URI", "allow_loopback_insecure": true, "database": "aivact_lab", "collection": fmt.Sprintf("bounds_%d", time.Now().UnixNano()), "columns": []any{"id", "value"}}
	opts, e := mongoOptions(s)
	if e != nil {
		t.Fatal(e)
	}
	client, e := mongo.Connect(opts)
	if e != nil {
		t.Fatal(e)
	}
	defer client.Disconnect(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	coll := client.Database("aivact_lab").Collection(s.String("collection"))
	defer coll.Drop(context.Background())
	docs := make([]any, 101)
	for i := range docs {
		docs[i] = bson.D{{Key: "id", Value: fmt.Sprint(i)}, {Key: "value", Value: int64(9007199254740993)}}
	}
	if _, e = coll.InsertMany(ctx, docs); e != nil {
		t.Fatal(e)
	}
	rows, e := readMongoDB(ctx, s)
	if e != nil || len(rows) != 101 {
		t.Fatalf("multi-batch rows=%d err=%v", len(rows), e)
	}
	if rows[0].(map[string]any)["value"] != json.Number("9007199254740993") {
		t.Fatal("integer precision lost")
	}
	docs = make([]any, MaxRows+1-101)
	for i := range docs {
		docs[i] = bson.D{{Key: "id", Value: fmt.Sprint(i + 101)}}
	}
	if _, e = coll.InsertMany(ctx, docs); e != nil {
		t.Fatal(e)
	}
	if _, e = readMongoDB(ctx, s); e != ErrLimit {
		t.Fatalf("row bound: %v", e)
	}
}
