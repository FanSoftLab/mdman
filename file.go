package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/FanSoftLab/mdman/locales"
)

// said is an error whose text follows the language of the window.
type said struct{ say func() string }

func (e *said) Error() string { return e.say() }

var (
	errNotText     = &said{locales.ErrNotText}
	errNotPicture  = &said{locales.ErrNotPicture}
	errChanged     = &said{locales.ErrChanged}
	errNotRegular  = &said{locales.ErrNotRegular}
	errTooBig      = &said{func() string { return locales.ErrTooBig(maxFile >> 20) }}
	errNetworkPath = &said{locales.ErrNetworkPath}
)

// maxFile keeps a mistaken click on a huge file from freezing the app.
const maxFile = 64 << 20

// readText reads a Markdown file and the time it was last changed.
func readText(path string) (string, time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", time.Time{}, err
	}
	if !info.Mode().IsRegular() {
		return "", time.Time{}, errNotRegular
	}
	if info.Size() > maxFile {
		return "", time.Time{}, errTooBig
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", time.Time{}, err
	}
	if !utf8.Valid(data) {
		return "", time.Time{}, errNotText
	}

	return string(data), info.ModTime(), nil
}

// writeFile replaces the file in one step, so a crash leaves either the old text
// or the new one. It returns errChanged when the file is not the one read at
// known, unless known is zero. perm is for a file that is not there yet.
func writeFile(path string, data []byte, known time.Time, perm fs.FileMode) (time.Time, error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real // write to the target, and keep the link
	}

	exists := false
	if info, err := os.Stat(path); err == nil {
		if !info.Mode().IsRegular() {
			return time.Time{}, errNotRegular
		}
		if !known.IsZero() && !info.ModTime().Equal(known) {
			return time.Time{}, errChanged
		}
		// A rename would pass over a file made read-only.
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return time.Time{}, err
		}
		if err := f.Close(); err != nil {
			return time.Time{}, err
		}
		exists, perm = true, info.Mode().Perm()
	}

	err := replaceFile(path, data, perm)
	if exists && errors.Is(err, fs.ErrPermission) {
		// A file the user may write in a folder they may not.
		err = os.WriteFile(path, data, perm)
	}
	if err != nil {
		return time.Time{}, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}

	return info.ModTime(), nil
}

func replaceFile(path string, data []byte, perm fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mdman-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // nothing to remove once renamed

	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Chmod(perm), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}

// withExtension names a file saved without an extension as Markdown, and reports
// whether it did.
func withExtension(path string) (string, bool) {
	if filepath.Ext(path) != "" {
		return path, false
	}

	return path + ".md", true
}

// isNetworkPath tells the Windows paths to another computer: opening one sends
// the user's credentials there.
func isNetworkPath(path string) bool {
	path = strings.ReplaceAll(path, `\`, "/")

	return strings.HasPrefix(path, "//") || strings.HasPrefix(path, "/??/")
}

// shortError says what went wrong without the path, which the message around it
// names.
func shortError(err error) string {
	var at *fs.PathError
	if errors.As(err, &at) {
		return at.Err.Error()
	}

	return fmt.Sprint(err)
}
