package project

import (
	"path/filepath"
	"testing"
)

func TestPackageMapRejectsMalformedEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package_config.json")
	for name, bad := range map[string]string{
		"missing name":       `{"rootUri":"other/"}`,
		"missing root":       `{"name":"other"}`,
		"invalid name":       `{"name":"bad/name","rootUri":"other/"}`,
		"duplicate name":     `{"name":"valid","rootUri":"other/"}`,
		"duplicate root":     `{"name":"other","rootUri":"valid/"}`,
		"package URI escape": `{"name":"other","rootUri":"other/","packageUri":"../outside/"}`,
		"invalid version":    `{"name":"other","rootUri":"other/","languageVersion":"3.01"}`,
		"null version":       `{"name":"other","rootUri":"other/","languageVersion":null}`,
		"invalid type":       `{"name":"other","rootUri":"other/","packageUri":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			writeFile(t, path, `{"configVersion":2,"packages":[{"name":"valid","rootUri":"valid/"},`+bad+`]}`)
			if got := ParsePackagesFile(path).List; len(got) != 0 {
				t.Fatalf("retained packages from invalid config: %v", got)
			}
		})
	}
}
