package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The license file must match the Go modules and npm packages in use; when it
// does not, run `./build.sh licenses`.
func TestThirdPartyLicenses(t *testing.T) {
	data, err := os.ReadFile("frontend/static/third-party-licenses.txt")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)

	for _, goos := range []string{"linux", "windows", "darwin"} {
		cmd := exec.Command("go", "list", "-tags", "desktop,production", "-deps",
			"-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=1")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", goos, err)
		}
		mods := map[string]bool{}
		for _, m := range strings.Split(string(out), "\n") {
			if m != "" {
				mods[m] = true
			}
		}
		if len(mods) == 0 {
			t.Fatalf("no modules found for %s", goos)
		}
		for m := range mods {
			if !strings.Contains(text, "\n"+m+" (") {
				t.Errorf("no license text for %s (%s)", m, goos)
			}
		}
	}

	var pkg struct{ Dependencies map[string]string }
	readJSON(t, "frontend/package.json", &pkg)
	var lock struct {
		Packages map[string]struct{ Version string }
	}
	readJSON(t, "frontend/package-lock.json", &lock)
	// Dependencies that no code in the built app imports.
	unused := map[string]bool{"codemirror": true, "jszip": true, "lucide-svelte": true, "@codemirror/theme-one-dark": true}
	for name := range pkg.Dependencies {
		if !unused[name] && !strings.Contains(text, "\nnpm "+name+" ") {
			t.Errorf("no license text for npm package %s", name)
		}
	}
	locked := map[string]bool{}
	for path, p := range lock.Packages {
		parts := strings.Split(path, "node_modules/")
		locked[parts[len(parts)-1]+" "+p.Version] = true
	}
	for _, m := range regexp.MustCompile(`(?m)^npm (\S+ \S+) \(`).FindAllStringSubmatch(text, -1) {
		if !locked[m[1]] {
			t.Errorf("license text for %s, which is not in package-lock.json", m[1])
		}
	}

	for _, s := range []string{"2025 Fathan", "Go standard library", "Octicons (", "Material Icons (", "Feather (", "Font Awesome Free ("} {
		if !strings.Contains(text, s) {
			t.Errorf("%q is missing", s)
		}
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
