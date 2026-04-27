package agent

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrNoSessionFiles = errors.New("no session files found")

type SourceFile struct {
	Path    string
	ModTime time.Time
	Size    int64
}

func DefaultSessionRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codex", "sessions"), nil
}

func ListSessionFiles(root string, reader Reader) ([]SourceFile, error) {
	extensions := map[string]bool{}
	for _, ext := range reader.Extensions() {
		extensions[strings.ToLower(ext)] = true
	}

	var files []SourceFile
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !extensions[strings.ToLower(filepath.Ext(path))] {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		files = append(files, SourceFile{
			Path:    path,
			ModTime: info.ModTime(),
			Size:    info.Size(),
		})
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNoSessionFiles
		}
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].ModTime.Equal(files[j].ModTime) {
			return files[i].Path > files[j].Path
		}
		return files[i].ModTime.After(files[j].ModTime)
	})

	return files, nil
}

func LatestSessionFile(root string, reader Reader) (SourceFile, error) {
	files, err := ListSessionFiles(root, reader)
	if err != nil {
		return SourceFile{}, err
	}
	if len(files) == 0 {
		return SourceFile{}, ErrNoSessionFiles
	}
	return files[0], nil
}
