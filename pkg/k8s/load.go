package k8s

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Load reads the objects in a manifest file, or in every .yaml, .yml and .json
// file below a directory, in path order. Hidden files and directories are
// skipped, and symlinked subdirectories are not followed. It also returns a
// warning for each object that is defined more than once.
func Load(path string) (map[string]map[string]interface{}, []string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		objects, duplicates, err := loadFile(path)
		if err != nil {
			return nil, nil, err
		}
		var warnings []string
		for _, key := range duplicates {
			warnings = append(warnings, fmt.Sprintf("%s defines %s more than once. The last one is used.", path, key))
		}
		return objects, warnings, nil
	}

	files, err := manifestFiles(path)
	if err != nil {
		return nil, nil, err
	}
	objects := make(map[string]map[string]interface{})
	source := make(map[string]string) // object key to the file it was last read from
	repeated := make(map[string]bool)
	for _, file := range files {
		found, duplicates, err := loadFile(file)
		if err != nil {
			return nil, nil, err
		}
		for _, key := range duplicates {
			repeated[key] = true
		}
		for key, obj := range found {
			if _, seen := objects[key]; seen {
				repeated[key] = true
			}
			objects[key] = obj
			source[key] = file
		}
	}

	var warnings []string
	for key := range repeated {
		warnings = append(warnings, fmt.Sprintf("%s defines %s more than once. The last one, in %s, is used.", path, key, source[key]))
	}
	sort.Strings(warnings)
	return objects, warnings, nil
}

func loadFile(path string) (map[string]map[string]interface{}, []string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close() // nolint:errcheck

	objects, duplicates, err := ParseYAMLStreamDuplicates(file)
	if err != nil {
		return nil, nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return objects, duplicates, nil
}

func manifestFiles(dir string) ([]string, error) {
	var files []string
	// DirFS, unlike filepath.WalkDir, also walks a dir that is itself a symlink.
	err := fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != "." && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".yaml", ".yml", ".json":
			files = append(files, filepath.Join(dir, filepath.FromSlash(name)))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	return files, nil
}
