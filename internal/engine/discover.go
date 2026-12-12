package engine

import (
	"os"
	"path/filepath"
	"strings"
)

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
}

func DiscoverScripts() ([]string, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var found []string

	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			name := entry.Name()

			if skipDirs[name] || (path != root && strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(entry.Name(), ".toml") {
			found = append(found, path)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return found, nil
}
