package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The license texts must be those of the Go modules in use. When they are not,
// run scripts/licenses.sh.
func TestThirdPartyLicenses(t *testing.T) {
	for _, goos := range []string{"linux", "windows", "darwin"} {
		cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", goos, err)
		}
		mods := strings.Fields(strings.ReplaceAll(string(out), " ", "@"))
		if len(mods) == 0 {
			t.Fatalf("no modules for %s", goos)
		}
		for _, m := range mods {
			if !strings.Contains(licenseTexts, "\n"+strings.Replace(m, "@", " ", 1)+" (") {
				t.Errorf("no license text for %s (%s)", m, goos)
			}
		}
	}
	for _, want := range []string{"2025 Fathan", "Go standard library", "STIX Two Math (", "Octicons (", "Material Icons (", "Feather (", "Font Awesome Free ("} {
		if !strings.Contains(licenseTexts, want) {
			t.Errorf("%q is missing", want)
		}
	}
}
