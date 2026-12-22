package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func testApp(t *testing.T) (*App, string) {
	t.Helper()
	ws := t.TempDir()
	a := &App{
		configDir:     t.TempDir(),
		settings:      map[string]interface{}{},
		recentFileMax: 20,
		media:         newMediaCache(32, 64<<20),
	}
	if err := a.SetWorkspace(ws); err != nil {
		t.Fatal(err)
	}
	return a, ws
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWorkspaceBoundary(t *testing.T) {
	a, ws := testApp(t)
	put(t, filepath.Join(ws, "a.md"), "a")
	for _, rel := range []string{"", ".", "x/..", "..", "../other"} {
		if err := a.DeletePath(rel); !errors.Is(err, os.ErrPermission) {
			t.Errorf("DeletePath(%q) = %v, want ErrPermission", rel, err)
		}
	}
	if _, err := a.ReadFile("../../etc/passwd"); !errors.Is(err, os.ErrPermission) {
		t.Errorf("traversal read = %v", err)
	}
	if get(t, filepath.Join(ws, "a.md")) != "a" {
		t.Error("workspace content changed")
	}
}

func TestResolvePathFilesystemRoot(t *testing.T) {
	a, _ := testApp(t)
	a.workspace = string(os.PathSeparator)
	if _, err := a.resolvePath("tmp"); err != nil {
		t.Errorf("root workspace: %v", err)
	}
}

func TestRenameKeepsExistingTarget(t *testing.T) {
	a, ws := testApp(t)
	put(t, filepath.Join(ws, "a.md"), "a")
	put(t, filepath.Join(ws, "b.md"), "b")
	if err := a.RenamePath("a.md", "b.md"); !errors.Is(err, os.ErrExist) {
		t.Fatalf("err = %v, want ErrExist", err)
	}
	if get(t, filepath.Join(ws, "b.md")) != "b" {
		t.Error("target was overwritten")
	}
	if err := a.RenamePath("a.md", "c.md"); err != nil {
		t.Error(err)
	}
}

func TestWriteFileKeepsModeAndSymlink(t *testing.T) {
	a, ws := testApp(t)
	target := filepath.Join(ws, "real.md")
	link := filepath.Join(ws, "link.md")
	put(t, target, "old")
	if err := os.Chmod(target, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	if err := a.WriteFile(link, "new"); err != nil {
		t.Fatal(err)
	}
	if get(t, target) != "new" {
		t.Error("symlink target not updated")
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced by a regular file")
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0600 {
		t.Errorf("mode = %v, want 0600", fi.Mode().Perm())
	}
	entries, _ := os.ReadDir(ws)
	if len(entries) != 2 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestReadFileRefusesNonText(t *testing.T) {
	a, ws := testApp(t)
	put(t, filepath.Join(ws, "cp1251.md"), "\xcf\xf0\xe8\xe2\xb3\xf2")
	if _, err := a.ReadFile("cp1251.md"); err == nil {
		t.Error("non-UTF-8 file accepted")
	}
	if _, err := a.ReadFile("."); err == nil {
		t.Error("directory accepted")
	}
}

func TestResolveMediaURL(t *testing.T) {
	a, ws := testApp(t)
	md := filepath.Join(ws, "n.md")
	put(t, md, "x")
	put(t, filepath.Join(ws, "my pic.png"), "p")
	put(t, filepath.Join(ws, "100%.png"), "p")
	put(t, filepath.Join(ws, "secret.txt"), "s")
	for _, src := range []string{"my%20pic.png", "./my pic.png", "my%20pic.png?v=2", "100%.png"} {
		got, err := a.ResolveMediaURL(md, src)
		if err != nil || !strings.HasPrefix(got, "data:image/png;base64,") {
			t.Errorf("%q: %q, %v", src, got, err)
		}
	}
	if _, err := a.ResolveMediaURL(md, "secret.txt"); err == nil {
		t.Error("non-image served")
	}
}

func TestSettingsConcurrentSaves(t *testing.T) {
	a, ws := testApp(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.SaveSettings(map[string]interface{}{"n": float64(i), "recentFileMax": float64(5 + i), "workspace": "/evil"})
			a.AddRecent(filepath.Join(ws, "f.md"))
		}()
	}
	wg.Wait()
	b := &App{configDir: a.configDir, settings: map[string]interface{}{}}
	b.loadSettings()
	if b.settings["n"] != a.settings["n"] || b.settings["n"] == nil {
		t.Errorf("disk %v, memory %v", b.settings["n"], a.settings["n"])
	}
	if a.GetWorkspace() != ws || b.settings["workspace"] != ws {
		t.Error("SaveSettings changed the workspace")
	}
	if fi, _ := os.Stat(a.settingsPath()); fi.Mode().Perm() != 0600 {
		t.Errorf("settings mode = %v", fi.Mode().Perm())
	}
}

func TestListFiles(t *testing.T) {
	a, ws := testApp(t)
	for _, d := range []string{"empty", "full", ".hidden"} {
		if err := os.Mkdir(filepath.Join(ws, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	put(t, filepath.Join(ws, "full", "x.md"), "")
	put(t, filepath.Join(ws, "b.md"), "")
	put(t, filepath.Join(ws, "z.png"), "")
	nodes, err := a.ListFiles("")
	if err != nil || len(nodes) != 3 {
		t.Fatalf("nodes = %+v, %v", nodes, err)
	}
	if nodes[0].HasChildren || !nodes[1].HasChildren || nodes[2].Name != "b.md" {
		t.Errorf("nodes = %+v", nodes)
	}
}

func TestAbsArgs(t *testing.T) {
	got := absArgs([]string{"a.md", "/x/b.md", "-flag", "", "../c.md"}, "/home/u")
	if strings.Join(got, "|") != "/home/u/a.md|/x/b.md|/home/c.md" {
		t.Errorf("got %v", got)
	}
}
