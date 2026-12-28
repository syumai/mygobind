package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPermissions(t *testing.T) {
	p := Permissions{Clipboard: []string{"read"}, Shell: []string{"OpenExternal"},
		Dial: []Endpoint{{"tcp", "example.test", 443}}, Resolve: []string{"example.test"},
		Listen: []Endpoint{{"tcp", "127.0.0.1", 8000}}, Exec: [][]string{{"/bin/echo", "hi"}}}
	for key, want := range map[string]bool{"Clipboard.ReadText": true, "Clipboard.WriteHTML": false, "Clipboard.Clear": false, "Clipboard.Unknown": false, "Shell.OpenExternal": true, "Shell.OpenPath": false, "Shell.TrashItem": false, "Window.Close": true} {
		if p.AllowsMethod(key) != want {
			t.Error(key)
		}
	}
	if !p.CanResolve("example.test") || p.CanResolve("other.test") || !p.CanDial("tcp", "example.test", "192.0.2.1", 443) || p.CanDial("tcp", "", "192.0.2.1", 443) || p.CanDial("tcp", "example.test", "192.0.2.1", 80) {
		t.Error("outbound policy")
	}
	if !p.CanListen("tcp", "127.0.0.1:8000") || p.CanListen("tcp", "0.0.0.0:8000") || p.CanListen("udp", "127.0.0.1:8000") {
		t.Error("inbound policy")
	}
	if !p.CanSpawn("/bin/echo", []string{"hi"}) || p.CanSpawn("/bin/echo", []string{"hi", "extra"}) || p.CanExec("/bin/echo", []string{"else", "hi"}) {
		t.Error("executable policy")
	}
	for _, engine := range []string{"php", "perl", "python"} {
		if p.Validate(engine, []string{"Shell.OpenExternal"}) == nil {
			t.Errorf("accepted unsupported features on %s", engine)
		}
	}
}
func TestRootBoundary(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(outside, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err != nil {
		t.Skip(err)
	}
	f, err := (Permissions{FS: &Filesystem{Root: dir, Write: true}}).Files()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, name := range []string{"escape", "../file", outside} {
		if file, err := f.Open(name); err == nil {
			file.Close()
			t.Errorf("opened %q", name)
		}
	}
}
