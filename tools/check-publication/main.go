package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Aivact/Aivact/internal/publication"
)

func main() {
	dist := flag.String("dist", "", "Also inspect release .tar.gz archives")
	flag.Parse()
	problems, e := publication.Git(".")
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if *dist != "" {
		paths, e := filepath.Glob(filepath.Join(*dist, "*.tar.gz"))
		if e != nil || len(paths) == 0 {
			problems = append(problems, "No release archives found")
		}
		for _, p := range paths {
			if e := publication.Archive(p); e != nil {
				problems = append(problems, filepath.Base(p)+": "+e.Error())
			}
		}
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("Publication allowlist and credential-pattern checks passed.")
}
