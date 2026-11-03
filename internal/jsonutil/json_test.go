package jsonutil

import (
	"strings"
	"testing"
)

func TestStrictJSON(t *testing.T) {
	if _, e := Decode([]byte(strings.Repeat("9", 4097))); e == nil {
		t.Fatal("unbounded numeric token")
	}
	for _, s := range []string{`{"a":1,"a":2}`, `NaN`, `Infinity`, `1e9999`, `[1] true`, `"\ud800"`, `"\udc00"`, `"\ud800\u1234"`, string([]byte{'"', 0xff, '"'}), strings.Repeat("[", 66) + "0" + strings.Repeat("]", 66)} {
		if _, e := Decode([]byte(s)); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}
func TestCanonical(t *testing.T) {
	cases := map[string]string{`{"z":1.00,"a":"é<\u003e"}`: `{"a":"é<>","z":1.0}`, `[-0,1e0,123456789012345678901234567890]`: `[0,1.0,123456789012345678901234567890]`, `"\ud83d\ude80"`: `"🚀"`}
	for in, want := range cases {
		v, e := Decode([]byte(in))
		if e != nil {
			t.Fatal(e)
		}
		b, e := Canonical(v)
		if e != nil || string(b) != want {
			t.Fatalf("%s: %s %v", in, b, e)
		}
	}
	a, _ := Decode([]byte(`1`))
	for _, s := range []string{`1.0`, `true`, `"1"`} {
		b, _ := Decode([]byte(s))
		if Equal(a, b) {
			t.Fatal("lost type")
		}
	}
}
func FuzzStrictJSON(f *testing.F) {
	for _, s := range []string{`{"a":1}`, `[null,true,"🚀",1.0]`, `{"a":1,"a":2}`, `"\ud800"`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 65536 {
			return
		}
		v, e := Decode(b)
		if e != nil {
			return
		}
		c, e := Canonical(v)
		if e != nil {
			t.Fatal(e)
		}
		w, e := Decode(c)
		if e != nil || !Equal(v, w) {
			t.Fatal("unstable canonical encoding")
		}
	})
}
