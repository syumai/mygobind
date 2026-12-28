package policy

import (
	"io/fs"
	"os"
	"strings"
)

// Files keeps host operations relative to an open directory handle.
type Files struct {
	root  *os.Root
	write bool
}

func (p Permissions) Files() (*Files, error) {
	if p.FS == nil {
		return nil, nil
	}
	r, err := os.OpenRoot(p.FS.Root)
	if err != nil {
		return nil, err
	}
	return &Files{r, p.FS.Write}, nil
}
func (f *Files) Close() {
	if f != nil {
		f.root.Close()
	}
}
func (f *Files) Open(name string) (fs.File, error) { return f.root.Open(name) }
func (f *Files) OpenFile(name string, flags int, perm fs.FileMode) (fs.File, error) {
	return f.OpenHost(name, flags, perm)
}
func (f *Files) OpenHost(name string, flags int, perm fs.FileMode) (*File, error) {
	if !f.write && flags&(os.O_WRONLY|os.O_RDWR|os.O_CREATE|os.O_APPEND|os.O_TRUNC) != 0 {
		return nil, fs.ErrPermission
	}
	file, err := f.root.OpenFile(name, flags, perm.Perm())
	if err != nil {
		return nil, err
	}
	return &File{file}, nil
}

type File struct{ *os.File }

func (f *File) Chmod(fs.FileMode) error                 { return fs.ErrPermission }
func (f *File) Chown(int, int) error                    { return fs.ErrPermission }
func (f *Files) Stat(name string) (fs.FileInfo, error)  { return f.root.Stat(name) }
func (f *Files) Lstat(name string) (fs.FileInfo, error) { return f.root.Lstat(name) }
func (f *Files) Mkdir(name string, perm fs.FileMode) error {
	if !f.write {
		return fs.ErrPermission
	}
	return f.root.Mkdir(name, perm.Perm())
}
func (f *Files) Remove(name string) error {
	if !f.write {
		return fs.ErrPermission
	}
	return f.root.Remove(name)
}
func (f *Files) Rename(a, b string) error {
	if !f.write {
		return fs.ErrPermission
	}
	return f.root.Rename(a, b)
}

// Perl and Python need their private standard libraries at the guest root.
func Mounted(path string) (string, bool) {
	if path == "host" {
		return ".", true
	}
	return strings.CutPrefix(path, "host/")
}
