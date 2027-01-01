// Command mdman is a desktop Markdown editor with a live preview. Its interface is
// native, drawn by MyGo without a web view.
//
//	mdman [-version] [file.md | folder ...]
//
// build.sh sets the variables below; see CONTRIBUTING.md.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// What -ldflags set at build time.
var (
	version     = "dev"
	buildTime   = "unknown"
	buildCommit = "unknown"
	buildSource = "local"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Printf("mdman %s (commit %s, built %s, source %s)\n", version, buildCommit, buildTime, buildSource)
		return
	}

	mygo.App.SetName("mdman")
	mygo.App.SetVersion(version)
	if !mygo.App.RequestSingleInstanceLock() {
		return // the files go to the window that is open
	}

	dir := configDir()
	inherit(dir)
	a := newApp(dir)
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		if a.win == nil {
			return
		}
		a.win.Update(func() { a.loadAll(fileArgs(args, workingDir)) })
		a.win.Restore()
		a.win.Focus()
	})
	if runtime.GOOS == "darwin" { // elsewhere files come as arguments
		mygo.App.OnOpenFiles(func(paths []string) {
			mygo.App.WhenReady(func() { a.win.Update(func() { a.loadAll(paths) }) })
		})
	}

	mygo.App.WhenReady(func() { a.makeWindow(dir) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// makeWindow opens the window, with the files of the command line.
func (a *app) makeWindow(dir string) {
	opts := mygo.WindowOptions{
		Title: "mdman", Width: 1280, Height: 800, MinWidth: 900, MinHeight: 600,
		BackgroundColor: "light-dark(#ffffff, #0d1117)", StateKey: "main", Content: ui.View(a.view),
	}
	oldWindow(filepath.Join(dir, "window.json"), &opts)
	a.win = mygo.NewWindow(opts)

	a.win.OnClose(func(e *mygo.CloseEvent) {
		if a.closing || !a.unsaved() {
			a.saveSettings()
			return
		}
		// The answers come after this, and then the window closes anew: Close
		// called in here does nothing.
		e.PreventDefault()
		a.closeAll(func() {
			a.closing = true
			a.win.Close()
		})
	})
	a.win.OnFileDrop(func(e *mygo.FileDropEvent) {
		if len(e.Paths) > 0 {
			a.win.Update(func() { a.loadAll(e.Paths) })
		}
	})
	a.win.Update(func() {
		cwd, _ := os.Getwd()
		a.start(fileArgs(flag.Args(), cwd))
	})
}

// fileArgs returns the files among the arguments of a launch in folder dir.
func fileArgs(args []string, dir string) (files []string) {
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		if u, err := url.Parse(arg); err == nil && u.Scheme == "file" && (u.Host == "" || u.Host == "localhost") {
			arg = filepath.FromSlash(u.Path) // a Linux file manager opens files so
		}
		if !filepath.IsAbs(arg) {
			arg = filepath.Join(dir, arg)
		}
		files = append(files, arg)
	}

	return files
}

// oldWindow takes the size that earlier builds kept. MyGo keeps its own since.
func oldWindow(path string, opts *mygo.WindowOptions) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var was struct {
		Width, Height int
		Maximised     bool
	}
	if json.Unmarshal(data, &was) != nil {
		return
	}
	if was.Width >= opts.MinWidth && was.Height >= opts.MinHeight {
		opts.Width, opts.Height = was.Width, was.Height
	}
	opts.Maximized = was.Maximised
}
