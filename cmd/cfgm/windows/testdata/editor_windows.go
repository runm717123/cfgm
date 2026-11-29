package main

import (
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	content := "name = 'editor_saved'\n"
	if filepath.Base(os.Args[1]) == "config.yml" {
		content = "applications: []\n# saved by config editor\n"
	}
	if err := os.WriteFile(os.Args[1], []byte(content), 0600); err != nil {
		os.Exit(1)
	}
}
