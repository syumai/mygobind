//go:build desktop

package main

import (
	"context"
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
				args := []string{"build", "-o", app}
				if allow {
					args = append(args, "--allow", "NewWindow,Page.LoadHTML", "--allow", "Page.OnDidFinishLoad,Page.Eval")
				}
				build := exec.Command(cli, append(args, source)...)
				build.Dir = dir
				if out, err := build.CombinedOutput(); err != nil {
					t.Fatalf("build: %v: %s", err, out)
				}
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
				command := exec.CommandContext(ctx, app)
				command.Dir = dir
				out, err := command.CombinedOutput()
				cancel()
				if allow && err != nil {
					t.Fatalf("WebView: %v: %s", err, out)
				}
				if !allow && (err == nil || !strings.Contains(string(out), "NewWindow: permission denied")) {
					t.Fatalf("expected denial, got %v: %s", err, out)
				}
			}
		})
	}
}
