package main

import (
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FanSoftLab/mdman/locales"
)

var (
	errNoFolder = &said{locales.ErrNoFolder}
	errNoFile   = &said{locales.ErrNoFile}
)

// localLink splits a link to a file into its path and the heading after #. Links
// to other places, as the web and mail, are not local.
func localLink(link string) (path, anchor string, ok bool) {
	u, err := url.Parse(link)
	if err != nil {
		// Not an address by the rules, as "100%.md", but it may be a name.
		if strings.Contains(link, "://") {
			return "", "", false
		}
		path, anchor, _ = strings.Cut(link, "#")

		return path, anchor, path != ""
	}
	if u.Scheme != "" && u.Scheme != "file" || u.Host != "" && u.Host != "localhost" {
		return "", "", false
	}
	if u.Path == "" {
		return "", "", false
	}

	return u.Path, u.Fragment, true
}

// findLinked returns the file that path means in a document of folder dir. As on
// GitHub, one that starts with / counts from the top of the project, and a folder
// means its README.
func findLinked(dir, path string) (string, error) {
	if isNetworkPath(path) {
		return "", errNetworkPath
	}
	path = filepath.FromSlash(path)

	var tries []string
	if filepath.IsAbs(path) {
		tries = append(tries, path)
		for up := dir; up != ""; up = filepath.Dir(up) {
			tries = append(tries, filepath.Join(up, path))
			if up == filepath.Dir(up) {
				break
			}
		}
	} else if dir == "" {
		return "", errNoFolder
	} else {
		tries = append(tries, filepath.Join(dir, path))
	}

	for _, try := range tries {
		found, info := existing(try)
		if info == nil {
			continue
		}
		if !info.IsDir() {
			return found, nil
		}
		for _, index := range []string{"README.md", "index.md"} {
			if in, info := existing(filepath.Join(found, index)); info != nil && !info.IsDir() {
				return in, nil
			}
		}
	}

	return "", errNoFile
}

// existing returns the file at path, or the one whose name differs only in case:
// changelog.md is often CHANGELOG.md.
func existing(path string) (string, os.FileInfo) {
	if info, err := os.Stat(path); err == nil {
		return path, info
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		return "", nil
	}
	i := slices.IndexFunc(entries, func(e os.DirEntry) bool { return strings.EqualFold(e.Name(), filepath.Base(path)) })
	if i < 0 {
		return "", nil
	}
	path = filepath.Join(filepath.Dir(path), entries[i].Name())
	info, err := os.Stat(path)
	if err != nil {
		return "", nil
	}

	return path, info
}

// isMarkdown tells the files that have a preview. A new document has one.
func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mdx", ".txt":
		return true
	}

	return path == ""
}
