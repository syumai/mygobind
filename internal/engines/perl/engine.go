package perl

import (
	"context"
	"fmt"
	"os"

	rt "github.com/goccy/go-perl"
	rtfs "github.com/goccy/go-perl/fs"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

func Open(ctx context.Context, p policy.Permissions, call func(string) (string, error)) (*host.Engine, error) {
	files, err := p.Files()
	if err != nil {
		return nil, err
	}
	cfg := rt.Config{Env: p.Environment(), Stdin: p.Input(), Stdout: p.Output(), Stderr: p.Errors()}
	cfg.Resolve = p.CanResolve
	cfg.Dial = p.CanDial

	if files != nil {
		private, err := rt.WithStdlib(rtfs.NewMemFS())
		if err != nil {
			files.Close()
			return nil, err
		}
		cfg.FS = &mountedFS{private, files}
	}
	vm, err := rt.New(cfg)
	if err != nil {
		files.Close()
		return nil, err
	}
	err = vm.Bind("_mygobind_call", func(args []rt.Value) ([]rt.Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("expected one request")
		}
		s, err := rt.As[rt.ScalarValue](args[0])
		if err != nil {
			return nil, err
		}
		result, err := call(s.String())
		return []rt.Value{rt.ValueOf(result)}, err
	})
	if err != nil {
		vm.Close()
		files.Close()
		return nil, err
	}
	return &host.Engine{Close: func() { vm.Close(); files.Close() }, Eval: func(code string) error {
		r, err := vm.Eval(ctx, code)
		if err != nil {
			return err
		}
		fmt.Fprint(p.Output(), r.Stdout)
		fmt.Fprint(p.Errors(), r.Stderr)
		if r.Error != nil {
			return r.Error
		}
		return nil
	}}, nil
}

// Keep the standard library and temporary files in the interpreter's own
// memory. Only paths under /host reach the configured directory.
type mountedFS struct {
	rtfs.FS
	host *policy.Files
}

func (m *mountedFS) OpenFile(path string, flags int, perm os.FileMode) (rtfs.File, error) {
	if rel, ok := policy.Mounted(path); ok {
		f, err := m.host.OpenHost(rel, flags, perm)
		if err != nil {
			return nil, err
		}
		return f, nil
	}
	return m.FS.OpenFile(path, flags, perm)
}
func (m *mountedFS) Stat(path string) (os.FileInfo, error) {
	if rel, ok := policy.Mounted(path); ok {
		return m.host.Stat(rel)
	}
	return m.FS.Stat(path)
}
func (m *mountedFS) Lstat(path string) (os.FileInfo, error) {
	if rel, ok := policy.Mounted(path); ok {
		return m.host.Lstat(rel)
	}
	return m.FS.Lstat(path)
}
func (m *mountedFS) Mkdir(path string, mode os.FileMode) error {
	if rel, ok := policy.Mounted(path); ok {
		return m.host.Mkdir(rel, mode)
	}
	return m.FS.Mkdir(path, mode)
}
func (m *mountedFS) Rename(a, b string) error {
	x, src := policy.Mounted(a)
	y, dst := policy.Mounted(b)
	if src != dst {
		return os.ErrPermission
	}
	if src {
		return m.host.Rename(x, y)
	}
	return m.FS.Rename(a, b)
}
func (m *mountedFS) Unlink(path string) error {
	if rel, ok := policy.Mounted(path); ok {
		return m.host.Remove(rel)
	}
	return m.FS.Unlink(path)
}
func (m *mountedFS) Rmdir(path string) error {
	if rel, ok := policy.Mounted(path); ok {
		return m.host.Remove(rel)
	}
	return m.FS.Rmdir(path)
}
