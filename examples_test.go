package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/syumai/mygobind/internal/example"
)

func TestExampleArguments(t *testing.T) {
	for _, args := range [][]string{
		{"unknown"}, {"list", "hono"}, {"build"}, {"run", "../rails"}, {"run", "rails", "hono"}, {"test", "hello-rb"}, {"build", "hello-exe"}, {"test", "hono", "bogus"},
	} {
		if err := examples(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestBundledHello(t *testing.T) {
	t.Chdir(t.TempDir())
	for ext := range langs {
		src, err := example.Prepare(sampleFiles, t.TempDir(), "hello-"+ext[1:], false)
		if err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(src); err != nil || info.Size() == 0 || filepath.Ext(src) != ext {
			t.Fatalf("missing %s: %v", src, err)
		}
	}
}
