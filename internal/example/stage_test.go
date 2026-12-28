package example

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestStageLocalApps(t *testing.T) {
	for _, name := range []string{"rails", "laravel"} {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			dirs := []string{"rails", "rails_support", "rails_gems", "vendor"}
			ext := "rb"
			overlay := "web/rails"
			if name == "laravel" {
				dirs = []string{"app", "bootstrap", "public", "resources", "routes", "vendor"}
				ext = "php"
				overlay = "web"
				t.Setenv("LARAVEL_ROOT", base)
				if err := os.WriteFile(filepath.Join(base, "composer.json"), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Setenv("RAILS_ROOT", base)
			}
			for _, dir := range dirs {
				if err := os.Mkdir(filepath.Join(base, dir), 0700); err != nil {
					t.Fatal(err)
				}
			}
			original := filepath.Join(base, dirs[0], "page")
			if err := os.WriteFile(original, []byte("starter"), 0600); err != nil {
				t.Fatal(err)
			}
			file := "web/page"
			if name == "laravel" {
				file = "web/app/page"
			}
			files := fstest.MapFS{
				"examples/" + name + "/main." + ext: {Data: []byte("entry")},
				"examples/" + name + "/mygo.json":   {Data: []byte("{}")},
				"examples/" + name + "/" + file:     {Data: []byte("custom")},
				"examples/shared/app.js":            {Data: []byte("shared")},
			}
			dir, err := Prepare(files, t.TempDir(), name, false)
			if err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]string{
				original: "starter", filepath.Join(dir, overlay, file[len("web/"):]): "custom",
				filepath.Join(dir, "web/shared/app.js"): "shared", filepath.Join(dir, "main."+ext): "entry",
			} {
				data, err := os.ReadFile(path)
				if err != nil || string(data) != want {
					t.Fatalf("%s: %q, %v", path, data, err)
				}
			}
		})
	}
}
