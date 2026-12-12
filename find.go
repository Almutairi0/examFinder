package main

import (
	"io/fs"
	"log"
	"path/filepath"
	"strings"
)

// Source - https://stackoverflow.com/a/67629473
// Posted by Zombo
// Retrieved 2026-07-09, License - CC BY-SA 4.0

func find(root string, exts ...string) []string {
	var matches []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		for _, want := range exts {
			if ext == want && !strings.HasPrefix(entry.Name(), "~$") {
				matches = append(matches, path)
				break
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("warning: error walking %q: %v", root, err)
	}
	return matches
}
