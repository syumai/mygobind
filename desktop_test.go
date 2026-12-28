//go:build desktop

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Build the real CLI once, then build and run each app outside the checkout.
func TestDesktop(t *testing.T) {
	dir := t.TempDir()
	cli := filepath.Join(dir, "mygobind")
	if out, err := exec.Command("go", "build", "-o", cli, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, lang := range []string{"pl", "js", "ts", "py", "php"} {
		t.Run(lang, func(t *testing.T) {
			source, err := filepath.Abs("testdata/smoke." + lang)
			if err != nil {
				t.Fatal(err)
			}
			app := filepath.Join(dir, "smoke "+lang)
			for _, allow := range []bool{false, true} {
				src, err := os.ReadFile(source)
				if err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(dir, "main."+lang), string(src))
				allowEnv := "[]"
				if allow {
					allowEnv = `["MYGOBIND_SMOKE"]`
				}
				put(t, filepath.Join(dir, "mygo.json"), fmt.Sprintf(`{"mygobind":{"entry":"main.%s","permissions":{"env":%s}}}`, lang, allowEnv))
				build := exec.Command(cli, "build", "-o", app)
				build.Dir = dir
				if out, err := build.CombinedOutput(); err != nil {
					t.Fatalf("build: %v: %s", err, out)
				}
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
				command := exec.CommandContext(ctx, app)
				command.Dir = dir
				command.Env = append(os.Environ(), "MYGOBIND_SMOKE=yes")
				out, err := command.CombinedOutput()
				cancel()
				if allow && err != nil {
					t.Fatalf("WebView: %v: %s", err, out)
				}
				if !allow && (err == nil || !strings.Contains(string(out), "missing environment permission")) {
					t.Fatalf("expected denial, got %v: %s", err, out)
				}
			}
		})
	}
}

func TestDesktopProject(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "mygo.json"), `{"name":"Project","version":"1.2.3","mygobind":{"entry":"app.py","permissions":{}}}`)
	put(t, filepath.Join(dir, "app.py"), `import mygobind as mygo
assert mygo.app_name() == "Project"
assert mygo.app_version() == "1.2.3"
mygo.app_quit()`)
	if err := run([]string{"build", dir}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, filepath.Join(dir, "dist", "Project")).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestDesktopNode(t *testing.T) {
	dir := t.TempDir()
	root := t.TempDir()
	put(t, filepath.Join(root, "input"), "hello")
	put(t, filepath.Join(dir, "mygo.json"), fmt.Sprintf(`{"mygobind":{"entry":"app.ts","permissions":{"fs":{"root":%q}}}}`, root))
	put(t, filepath.Join(dir, "app.ts"), `import mygo from "mygobind";
import {readFileSync} from "node:fs";
if (readFileSync("/input", "utf8") !== "hello") throw Error("filesystem");
for (const operation of [mygo.clipboardReadText, mygo.shellInstalledApps]) {
  let denied = false;
  try { operation(); } catch (error) { denied = String(error).includes("permission denied"); }
  if (!denied) throw Error("expected permission denial");
}
setTimeout(() => mygo.appQuit(), 10);`)
	if err := run([]string{"build", dir}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, filepath.Join(dir, "dist", filepath.Base(dir))).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
