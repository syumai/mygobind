package main

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestPackWeb(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(t.TempDir(), "web.zip")
	put(t, filepath.Join(dir, "index.php"), "hello")
	if err := packWeb(dir, dest); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(z, "index.php")
	z.Close()
	if err != nil || string(data) != "hello" {
		t.Fatal(string(data), err)
	}
	for _, name := range []string{".env", ".env.production", "master.key"} {
		path := filepath.Join(dir, name)
		put(t, path, "private")
		if err := packWeb(dir, dest); err == nil {
			t.Fatal(name)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if os.Symlink("index.php", filepath.Join(dir, "link")) == nil && packWeb(dir, dest) == nil {
		t.Fatal("symlink accepted")
	}
}
func TestWebConfig(t *testing.T) {
	for _, data := range []string{
		`{"entry":"main.php","permissions":{"webTemp":true}}`,
		`{"entry":"main.rb","webRoot":"web","permissions":{"webTemp":true}}`,
		`{"entry":"main.ts","webEntry":"../app.ts"}`,
		`{"entry":"main.ts","webEntry":"app.py"}`,
		`{"entry":"main.py","webEntry":"app.js"}`,
		`{"entry":"main.js","webEntry":"app.js","webRoot":"web"}`,
		`{"entry":"main.rb","webRoot":"../app"}`,
		`{"entry":"main.php","webRoot":"."}`,
		`{"entry":"main.ts","webRoot":"app"}`,
		`{"entry":"main.rb","permissions":{"exec":[["/bin/echo"]]}}`,
	} {
		if _, err := parseProject(t.TempDir(), []byte(`{"mygobind":`+data+`}`)); err == nil {
			t.Fatal(data)
		}
	}
}

func TestWorkerOutputCollision(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "mygo.json"), `{"mygobind":{"entry":"main.js","webEntry":"worker.js"}}`)
	put(t, filepath.Join(root, "main.js"), "")
	worker := filepath.Join(root, "worker.js")
	put(t, worker, "export default {}")
	if err := run([]string{"build", "-o", worker, root}); err == nil {
		t.Fatal("worker was overwritten")
	}
}
