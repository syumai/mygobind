package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/syumai/mygobind/internal/engines/js"
	"github.com/syumai/mygobind/internal/engines/perl"
	"github.com/syumai/mygobind/internal/engines/php"
	"github.com/syumai/mygobind/internal/engines/python"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

func openGuest(t *testing.T, open host.Factory, p policy.Permissions) *host.Engine {
	t.Helper()
	vm, err := open(t.Context(), p, host.New(nil, p).Call)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(vm.Close)
	return vm
}

func TestGuestFiles(t *testing.T) {
	for _, tc := range []struct {
		name        string
		open        host.Factory
		read, write string
	}{
		{"js", js.Open, `if(require("node:fs").readFileSync("/input","utf8")!=="hello") throw Error("read")`, `require("node:fs").writeFileSync("/output","done")`},
		{"py", python.Open, `assert open("/host/input").read()=="hello"`, `open("/host/output","w").write("done")`},
		{"pl", perl.Open, `open my $f,"<","/host/input" or die "$!"; die if <$f> ne "hello"; 1;`, `open my $f,">","/host/output" or die "$!"; print $f "done"; close $f;`},
		{"php", php.Open, `if (file_get_contents("/input") !== "hello") throw new Exception("read");`, `file_put_contents("/output","done");`},
	} {
		for _, write := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/write=%v", tc.name, write), func(t *testing.T) {
				dir := t.TempDir()
				put(t, filepath.Join(dir, "input"), "hello")
				vm := openGuest(t, tc.open, policy.Permissions{FS: &policy.Filesystem{Root: dir, Write: write}})
				if err := vm.Eval(tc.read); err != nil {
					t.Fatal(err)
				}
				err := vm.Eval(tc.write)
				value, readErr := os.ReadFile(filepath.Join(dir, "output"))
				if write && (err != nil || string(value) != "done") {
					t.Fatalf("write: %v, read: %v %s", err, readErr, value)
				}
				if !write && !os.IsNotExist(readErr) {
					t.Fatal("unexpected host write")
				}
			})
		}
	}
}

func TestGuestExec(t *testing.T) {
	if _, err := os.Stat("/bin/echo"); err != nil {
		t.Skip("no /bin/echo")
	}
	p := policy.Permissions{Exec: [][]string{{"/bin/echo", "ok"}}}
	for _, tc := range []struct {
		name string
		open host.Factory
		code string
	}{
		{"js", js.Open, `if(require("node:child_process").execFileSync("/bin/echo",["ok"]).toString().trim()!=="ok")throw Error("exec")`},
		{"py", python.Open, `import subprocess
assert subprocess.check_output(["/bin/echo","ok"])==b"ok\n"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := openGuest(t, tc.open, policy.Permissions{}).Eval(tc.code); err == nil {
				t.Error("unexpected exec")
			}
			if err := openGuest(t, tc.open, p).Eval(tc.code); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGuestDial(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	code := fmt.Sprintf("import socket\nsocket.create_connection(('127.0.0.1',%d)).close()", port)
	if err := openGuest(t, python.Open, policy.Permissions{}).Eval(code); err == nil {
		t.Fatal("unexpected network access")
	}
	p := policy.Permissions{Resolve: []string{"127.0.0.1"}, Dial: []policy.Endpoint{{Network: "tcp", Host: "127.0.0.1", Port: port}}}
	if err := openGuest(t, python.Open, p).Eval(code); err != nil {
		t.Fatal(err)
	}
}
