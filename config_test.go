package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestProject(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GOOS", "darwin")
	put(t, "mygo.json", `{"name":"Demo","version":"1.2.3","main":"./cmd","out":"build","mygobind":{"entry":"src/hello.ts","permissions":{"env":["DEMO"],"clipboard":["read"]}}}`)
	spec, err := resolveBuild("", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	root, _ := os.Getwd()
	if spec.input != filepath.Join(root, "src/hello.ts") || spec.output != filepath.Join(root, "build/Demo") || spec.name != "Demo" || spec.version != "1.2.3" || !slices.Equal(spec.permissions.Env, []string{"DEMO"}) {
		t.Fatalf("%+v", spec)
	}
	override, err := resolveBuild("", "mygo.json", "custom", []string{"Args"})
	if err != nil || !slices.Equal(override.grants, []string{"Args"}) || len(override.permissions.Clipboard) != 0 || override.output != "custom" {
		t.Fatalf("%+v %v", override, err)
	}
	put(t, "mygo.config.ts", "throw new Error('must not run')")
	if _, err = resolveBuild(".", "", "", nil); err == nil {
		t.Fatal("accepted ambiguous project")
	}
	put(t, "hello.ts", "")
	single, err := resolveBuild("hello.ts", "", "", nil)
	if err != nil || len(single.grants) != 0 {
		t.Fatalf("%+v %v", single, err)
	}
}

func TestBadProject(t *testing.T) {
	for _, data := range []string{
		`{}`, `{"mygobind":{"entry":"x.py","permission":["Args"]}}`,
		`{"mygobind":{"entry":"x.py","permissions":["Shell.*"]}}`,
		`{"mygobind":{"entry":"../x.py"}}`, `{"name":"../demo","mygobind":{"entry":"x.py"}}`,
		`{"out":"../bin","mygobind":{"entry":"x.py"}}`,
	} {
		if _, err := parseProject(t.TempDir(), []byte(data)); err == nil {
			t.Errorf("accepted %s", data)
		}
	}
}

func TestTypeScriptProject(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		if _, err = exec.LookPath("bun"); err != nil {
			t.Skip("no JS runtime")
		}
	}
	dir := t.TempDir()
	put(t, filepath.Join(dir, "mygo.config.ts"), `
 const entry: string = "hello.pl"
 export default async ({ command }: { command: string }) => ({
 name: command, mygobind: { entry, permissions: {shell:["OpenExternal"]} }
 })`)
	spec, err := resolveBuild(dir, "", "", nil)
	if err != nil || spec.name != "build" || filepath.Base(spec.input) != "hello.pl" || !slices.Equal(spec.permissions.Shell, []string{"OpenExternal"}) {
		t.Fatalf("%+v %v", spec, err)
	}
}
