package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/syumai/mygobind/internal/engines/js"
	"github.com/syumai/mygobind/internal/engines/perl"
	"github.com/syumai/mygobind/internal/engines/php"
	"github.com/syumai/mygobind/internal/engines/python"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

func TestBindings(t *testing.T) {
	t.Setenv("MYGOBIND_PRIVATE_TEST", "private")
	for _, tc := range []struct {
		ext    string
		open   host.Factory
		source string
	}{
		{".pl", perl.Open, `die if exists $ENV{MYGOBIND_PRIVATE_TEST}; MyGoBind::app_on_memory_warning(sub { MyGoBind::app_set_name("callback") }); MyGoBind::app_set_name("Perl");`},
		{".py", python.Open, `import mygobind, os
assert "MYGOBIND_PRIVATE_TEST" not in os.environ
mygobind.app_on_memory_warning(lambda: mygobind.app_set_name("callback"))
mygobind.app_set_name("Python")`},
		{".js", js.Open, `if (process.env.MYGOBIND_PRIVATE_TEST !== undefined) throw Error("host environment"); mygobind.appOnMemoryWarning(()=>mygobind.appSetName("callback")); mygobind.appSetName("JS");`},
		{".php", php.Open, `<?php if (getenv("MYGOBIND_PRIVATE_TEST") !== false) throw new Exception("host environment"); MyGoBind::appOnMemoryWarning(fn()=>MyGoBind::appSetName("callback")); MyGoBind::appSetName("PHP");`},
	} {
		t.Run(tc.ext, func(t *testing.T) {
			b := host.New(func(int) {}, policy.Permissions{})
			var calls []string
			vm, err := tc.open(t.Context(), policy.Permissions{}, func(req string) (string, error) { calls = append(calls, req); return b.Call(req) })
			if err != nil {
				t.Fatal(err)
			}
			defer vm.Close()
			lib, err := files.ReadFile("bindings/" + langs[tc.ext].lib)
			if err != nil {
				t.Fatal(err)
			}
			for _, code := range []string{string(lib), tc.source, "_mygobind_dispatch(1);"} {
				if err := vm.Eval(code); err != nil {
					t.Fatal(err)
				}
			}
			if len(calls) != 3 || !strings.Contains(calls[2], "callback") {
				t.Fatalf("calls: %v", calls)
			}
			if _, err = b.Call(`{"name":"Off","args":[1]}`); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestBuildErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "app.js")
	if err := os.WriteFile(file, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"build", "a.txt"}, {"build", "-o", file, file}, {"build", "missing.py"}} {
		if run(args) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestInvalidPermissions(t *testing.T) {
	for _, permission := range []string{"", "*", "Shell.*", "Clipboard.Read", "Args,", "Args\nApp.Quit"} {
		err := run([]string{"build", "--allow", permission, "examples/hello/hello.py"})
		if err == nil || !strings.Contains(err.Error(), "unknown permission") {
			t.Fatalf("permission %q: %v", permission, err)
		}
	}
}
