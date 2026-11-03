// Package jsonutil implements the versioned, strict JSON representation used by contracts.
package jsonutil

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrJSON = errors.New("Invalid or unsupported JSON")

// Decode rejects duplicate keys, ambiguous Unicode, non-finite floats and deep inputs.
// Integers are arbitrary precision; decimal/exponent numbers follow binary64 semantics.
func Decode(data []byte) (any, error) {
	if !utf8.Valid(data) || !validSurrogates(data) {
		return nil, ErrJSON
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	v, err := value(d, 0)
	if err != nil {
		return nil, ErrJSON
	}
	if _, err = d.Token(); err != io.EOF {
		return nil, ErrJSON
	}
	return v, nil
}

func value(d *json.Decoder, depth int) (any, error) {
	if depth > 64 {
		return nil, ErrJSON
	}
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch v := t.(type) {
	case json.Delim:
		switch v {
		case '{':
			m := map[string]any{}
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return nil, err
				}
				key, ok := k.(string)
				if !ok {
					return nil, ErrJSON
				}
				if _, exists := m[key]; exists {
					return nil, ErrJSON
				}
				m[key], err = value(d, depth+1)
				if err != nil {
					return nil, err
				}
			}
			end, err := d.Token()
			if err != nil || end != json.Delim('}') {
				return nil, ErrJSON
			}
			return m, nil
		case '[':
			a := []any{}
			for d.More() {
				x, err := value(d, depth+1)
				if err != nil {
					return nil, err
				}
				a = append(a, x)
			}
			end, err := d.Token()
			if err != nil || end != json.Delim(']') {
				return nil, ErrJSON
			}
			return a, nil
		default:
			return nil, ErrJSON
		}
	case json.Number:
		n, err := number(string(v))
		return json.Number(n), err
	default:
		return v, nil
	}
}

func number(s string) (string, error) {
	// Bound big-integer parsing/canonicalization work independently of body size.
	if len(s) > 4096 {
		return "", ErrJSON
	}
	if !strings.ContainsAny(s, ".eE") {
		n, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return "", ErrJSON
		}
		return n.String(), nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return "", ErrJSON
	}
	s = strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s, nil
}

// Canonical is aivact-json/2, not RFC 8785. It preserves integer/float distinctions.
func Canonical(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := appendValue(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func appendValue(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := appendValue(b, k); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := appendValue(b, x[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, v := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := appendValue(b, v); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	case json.Number:
		n, err := number(string(x))
		if err != nil {
			return err
		}
		b.WriteString(n)
	case string:
		if !utf8.ValidString(x) {
			return ErrJSON
		}
		e := json.NewEncoder(b)
		e.SetEscapeHTML(false)
		if err := e.Encode(x); err != nil {
			return err
		}
		b.Truncate(b.Len() - 1)
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		n, err := number(strconv.FormatFloat(x, 'e', -1, 64))
		if err != nil {
			return err
		}
		b.WriteString(n)
	default:
		return ErrJSON
	}
	return nil
}

func Hash(v any) (string, error) {
	b, e := Canonical(v)
	if e != nil {
		return "", e
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
func Equal(a, b any) bool {
	x, e := Canonical(a)
	y, f := Canonical(b)
	return e == nil && f == nil && bytes.Equal(x, y)
}
func Clone(v any) (any, error) {
	b, e := Canonical(v)
	if e != nil {
		return nil, e
	}
	return Decode(b)
}

// encoding/json substitutes U+FFFD for unpaired escapes, which could hide a change.
func validSurrogates(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		i++
		if i >= len(b) {
			return false
		}
		if b[i] != 'u' {
			continue
		}
		if i+4 >= len(b) {
			return false
		}
		n, e := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
		if e != nil {
			return false
		}
		i += 4
		if n >= 0xdc00 && n <= 0xdfff {
			return false
		}
		if n < 0xd800 || n > 0xdbff {
			continue
		}
		if i+6 >= len(b) || b[i+1] != '\\' || b[i+2] != 'u' {
			return false
		}
		m, e := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
		if e != nil || m < 0xdc00 || m > 0xdfff {
			return false
		}
		i += 6
	}
	return true
}
