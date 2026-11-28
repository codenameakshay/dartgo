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
	args := os.Args[1:]
	diagnostics := len(args) > 0 && args[0] == "--diagnostics"
	if diagnostics {
		args = args[1:]
	}
	for _, path := range args {
		fmt.Printf("=== %s\n", filepath.Base(path))
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if diagnostics {
			if _, err := project.ParseYAMLNode(string(data)); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("ok")
			}
		} else {
			fmt.Print(project.DumpYAML(string(data)))
		}
	}
}
