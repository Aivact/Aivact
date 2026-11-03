// Package schemas embeds the published schemas; binaries need no sidecar schema files.
package schemas

import (
	"embed"
	"errors"
	"sync"

	"github.com/Aivact/Aivact/internal/jsonutil"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed *.schema.json
var files embed.FS
var once sync.Once
var compiled map[string]*jsonschema.Schema
var compileErr error

type noNetwork struct{}

func (noNetwork) Load(string) (any, error) { return nil, errors.New("External schemas are disabled") }

func Document(name string) (any, error) {
	b, e := files.ReadFile(name + ".schema.json")
	if e != nil {
		return nil, e
	}
	return jsonutil.Decode(b)
}
func Validate(name string, v any) error {
	once.Do(func() {
		compiled = map[string]*jsonschema.Schema{}
		for _, name := range []string{"config", "contract", "contract3", "report", "control-request"} {
			d, e := Document(name)
			if e != nil {
				compileErr = e
				return
			}
			c := jsonschema.NewCompiler()
			c.UseLoader(noNetwork{})
			loc := "https://schemas.invalid/" + name
			if e = c.AddResource(loc, d); e != nil {
				compileErr = e
				return
			}
			s, e := c.Compile(loc)
			if e != nil {
				compileErr = e
				return
			}
			compiled[name] = s
		}
	})
	if compileErr != nil {
		return errors.New("Embedded schema initialization failed")
	}
	s, ok := compiled[name]
	if !ok {
		return errors.New("Unknown schema")
	}
	if e := s.Validate(v); e != nil {
		return errors.New("Document does not match published schema")
	}
	return nil
}
