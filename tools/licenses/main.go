// licenses writes redistribution notices without building or publishing a package.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Aivact/Aivact/internal/distribution"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./tools/licenses OUTPUT_DIRECTORY")
		os.Exit(2)
	}
	files, e := distribution.Metadata()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	for name, b := range files {
		p := filepath.Join(os.Args[1], filepath.FromSlash(name))
		if e = os.MkdirAll(filepath.Dir(p), 0755); e == nil {
			e = os.WriteFile(p, b, 0644)
		}
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}
}
