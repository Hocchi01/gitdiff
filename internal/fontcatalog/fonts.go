package fontcatalog

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"golang.org/x/image/font/sfnt"
)

// Installed returns the family names found in the operating system's font folders.
func Installed() []string {
	files := make(map[string]struct{})
	for _, root := range fontDirectories() {
		_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				if entry != nil && entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".ttf" || ext == ".otf" || ext == ".ttc" {
				files[path] = struct{}{}
			}
			return nil
		})
	}

	families := make(map[string]struct{})
	for path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var fonts []*sfnt.Font
		if strings.EqualFold(filepath.Ext(path), ".ttc") {
			collection, err := sfnt.ParseCollection(data)
			if err != nil {
				continue
			}
			fonts = make([]*sfnt.Font, collection.NumFonts())
			for i := range fonts {
				fonts[i], err = collection.Font(i)
				if err != nil {
					fonts[i] = nil
				}
			}
		} else {
			font, err := sfnt.Parse(data)
			if err != nil {
				continue
			}
			fonts = []*sfnt.Font{font}
		}
		for _, font := range fonts {
			if font == nil {
				continue
			}
			var buffer sfnt.Buffer
			name, _ := font.Name(&buffer, sfnt.NameIDTypographicFamily)
			if strings.TrimSpace(name) == "" {
				name, _ = font.Name(&buffer, sfnt.NameIDFamily)
			}
			name = strings.TrimSpace(name)
			if name != "" {
				families[name] = struct{}{}
			}
		}
	}

	result := make([]string, 0, len(families))
	for name := range families {
		result = append(result, name)
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i]) < strings.ToLower(result[j])
	})
	return result
}

func fontDirectories() []string {
	home, _ := os.UserHomeDir()
	var roots []string
	switch runtime.GOOS {
	case "darwin":
		roots = []string{"/System/Library/Fonts", "/Library/Fonts"}
		if home != "" {
			roots = append(roots, filepath.Join(home, "Library/Fonts"))
		}
	case "windows":
		if windir := os.Getenv("WINDIR"); windir != "" {
			roots = append(roots, filepath.Join(windir, "Fonts"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			roots = append(roots, filepath.Join(local, "Microsoft/Windows/Fonts"))
		}
	default:
		roots = []string{"/usr/share/fonts", "/usr/local/share/fonts"}
		if home != "" {
			roots = append(roots, filepath.Join(home, ".local/share/fonts"), filepath.Join(home, ".fonts"))
		}
	}
	return roots
}
