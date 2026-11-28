// Command yamldump prints internal/project's reading of each YAML file in the
// format oracle/bin/yaml.dart prints package:yaml's.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/codenameakshay/dartgo/internal/project"
)

func main() {
	for _, path := range os.Args[1:] {
		fmt.Printf("=== %s\n", filepath.Base(path))
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Print(project.DumpYAML(string(data)))
	}
}
