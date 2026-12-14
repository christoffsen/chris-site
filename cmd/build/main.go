// Command build generates the static site into dist/ and fails if any
// page breaks the site's rules (no inline code, accessibility basics,
// working internal links, palette contrast).
//
// Usage, from the repository root:
//
//	go run ./cmd/build
//	python3 -m http.server -d dist
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Christoffsen/chris-site/internal/build"
)

func main() {
	root := flag.String("root", ".", "repository root")
	out := flag.String("out", "dist", "output directory")
	flag.Parse()

	if err := build.Run(*root, *out); err != nil {
		fmt.Fprintln(os.Stderr, "build failed:")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("built", *out)
}
