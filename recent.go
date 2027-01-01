package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// recentFile is an entry of recent.json.
type recentFile struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	OpenedAt int64  `json:"openedAt"` // milliseconds of Unix time
}

// recents are the files opened last, the newest first.
type recents struct {
	files *ui.Signal[[]recentFile]
	path  string // of recent.json; nothing is kept when empty
}

func newRecents(path string) *recents {
	r := &recents{files: ui.NewSignalFunc[[]recentFile](nil, slices.Equal), path: path}
	if data, err := os.ReadFile(path); err == nil {
		var files []recentFile
		if json.Unmarshal(data, &files) == nil {
			r.files.Set(slices.DeleteFunc(files, func(f recentFile) bool { return f.Path == "" }))
		}
	}

	return r
}

// add puts path first, and keeps at most limit files.
func (r *recents) add(path string, limit int) error {
	files := []recentFile{{Path: path, Name: filepath.Base(path), OpenedAt: time.Now().UnixMilli()}}
	for _, f := range r.files.Peek() {
		if f.Path != path {
			files = append(files, f)
		}
	}

	return r.set(files[:min(len(files), max(limit, 1))])
}

func (r *recents) set(files []recentFile) error {
	r.files.Set(files)
	if r.path == "" {
		return nil
	}
	if files == nil {
		files = []recentFile{}
	}

	return writeJSON(r.path, files)
}
