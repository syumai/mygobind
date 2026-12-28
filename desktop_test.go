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
	languages := []string{"pl", "js", "ts", "py", "php", "rb"}
	for _, lang := range languages {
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

func TestDesktopRubyFiles(t *testing.T) {
	for _, write := range []bool{false, true} {
		dir, root := t.TempDir(), t.TempDir()
		file := filepath.Join(root, "input")
		put(t, file, "hello")
		put(t, filepath.Join(dir, "mygo.json"), fmt.Sprintf(`{"name":"RubyFiles","mygobind":{"entry":"app.rb","permissions":{"fs":{"root":%q,"write":%t}}}}`, root, write))
		prefix := ""
		want := "hello"
		if write {
			prefix = "/data"
			want = "updated"
		}
		put(t, filepath.Join(dir, "app.rb"), fmt.Sprintf(`MyGo = MyGoBind
path = "%s/input"
raise "unexpected file" unless File.read(path) == "hello"
File.write(path, "updated")
raise "guest write failed" unless File.read(path) == "updated"
[:clipboard_read_text, :shell_installed_apps].each do |operation|
  begin
    MyGo.public_send(operation)
    raise "permission unexpectedly granted"
  rescue RuntimeError => error
    raise unless error.message.include?("permission denied")
  end
end
MyGo.app_quit`, prefix))
		if err := run([]string{"build", dir}); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		out, err := exec.CommandContext(ctx, filepath.Join(dir, "dist", "RubyFiles")).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if data, err := os.ReadFile(file); err != nil || string(data) != want {
			t.Fatalf("host file %q: %v", data, err)
		}
	}
}

// Exercise run through the real CLI, with a working directory outside the repo.
func TestDesktopRun(t *testing.T) {
	root := t.TempDir()
	cli := filepath.Join(root, "mygobind")
	if out, err := exec.Command("go", "build", "-o", cli, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	project := filepath.Join(root, "My Project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(project, "mygo.json"), `{"name":"Quick Run","out":"release","mygobind":{"entry":"main.py","permissions":{"env":["MYGOBIND_RUN"]}}}`)
	put(t, filepath.Join(project, "main.py"), `import mygobind as mygo
import os
assert mygo.args() == ["--mode", "two words", "--allow", "日本語"]
assert os.getenv("MYGOBIND_RUN") == "yes"
assert mygo.app_name() == "Quick Run"
print("project started")
mygo.app_quit()`)
	put(t, filepath.Join(project, "solo.py"), `import mygobind as mygo
import os
assert os.getenv("MYGOBIND_RUN") is None
print("script started")
mygo.app_quit()`)
	put(t, filepath.Join(project, "bad.py"), `raise RuntimeError("expected failure")`)
	tmp := t.TempDir()
	for _, tc := range []struct {
		dir  string
		args []string
		want string
		fail bool
	}{
		{project, nil, "project started", false},
		{root, []string{"My Project"}, "project started", false},
		{root, []string{"--config", "My Project/mygo.json"}, "project started", false},
		{project, []string{"solo.py"}, "script started", false},
		{project, []string{"bad.py"}, "expected failure", true},
	} {
		args := append([]string{"run"}, tc.args...)
		args = append(args, "--", "--mode", "two words", "--allow", "日本語")
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		cmd := exec.CommandContext(ctx, cli, args...)
		cmd.Dir = tc.dir
		cmd.Env = append(os.Environ(), "MYGOBIND_RUN=yes", "TMPDIR="+tmp, "TMP="+tmp, "TEMP="+tmp)
		out, err := cmd.CombinedOutput()
		cancel()
		if (err != nil) != tc.fail || !strings.Contains(string(out), tc.want) {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
		if _, err := os.Stat(filepath.Join(project, "release")); !os.IsNotExist(err) {
			t.Fatal("run wrote to configured output directory")
		}
		files, err := os.ReadDir(tmp)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasPrefix(f.Name(), "mygobind-run-") {
				t.Fatalf("left temporary directory %q", f.Name())
			}
		}
	}
}

func TestDesktopClientOnly(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "mygo.json"), `{"mygobind":{"entry":"main.js","clientEntry":"ui.js"}}`)
	put(t, filepath.Join(root, "ui.js"), `document.querySelector("#app").textContent = "Client ready";`)
	put(t, filepath.Join(root, "main.js"), `import mygo from "mygobind";
const win = mygo.newWindow({hidden:true});
mygo.pageOnDidFinishLoad(win, () => {
  if (mygo.pageEval(win, "document.querySelector('#app')?.textContent") !== "Client ready") throw Error("Missing UI");
  mygo.appQuit();
});
mygo.pageLoadUrl(win, "app://localhost/");`)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "run", ".", "run", root).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
