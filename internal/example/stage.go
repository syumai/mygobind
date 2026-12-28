// Package example stages the CLI's bundled examples in private build directories.
package example

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Prepare returns a script path or a complete project for the normal builder.
func Prepare(files fs.FS, work, name string, test bool) (string, error) {
	dir := filepath.Join(work, "project")
	if ext, ok := strings.CutPrefix(name, "hello-"); ok {
		script := "hello." + ext
		data, err := fs.ReadFile(files, "examples/hello/"+script)
		if err != nil {
			return "", err
		}
		path := filepath.Join(work, script)
		return path, os.WriteFile(path, data, 0600)
	}
	if name != "rails" && name != "laravel" && name != "hono" {
		return "", fmt.Errorf("unknown framework: %s", name)
	}
	sample, err := fs.Sub(files, "examples/"+name)
	if err != nil {
		return "", err
	}
	if name == "hono" {
		if err := os.CopyFS(dir, sample); err != nil {
			return "", err
		}
		if err := command(dir, "npm", "ci"); err != nil {
			return "", err
		}
		if test {
			if err := command(dir, "npx", "--no-install", "hono", "routes", "web/app.ts"); err != nil {
				return "", err
			}
			if err := command(dir, "npx", "--no-install", "hono", "batch", "requests.jsonl", "web/app.ts", "--compact"); err != nil {
				return "", err
			}
		}
		return dir, nil
	}
	root := filepath.Join(dir, "web")
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	entry := "main.php"
	overlay := root
	if name == "rails" {
		entry = "main.rb"
		overlay = filepath.Join(root, "rails")
		err = rails(work, root)
	} else {
		err = laravel(work, root)
	}
	if err != nil {
		return "", err
	}
	for _, path := range []string{entry, "mygo.json"} {
		if err := copyFile(sample, path, filepath.Join(dir, path)); err != nil {
			return "", err
		}
	}
	web, err := fs.Sub(sample, "web")
	if err != nil {
		return "", err
	}
	if err := copyTree(web, overlay); err != nil {
		return "", err
	}
	shared, err := fs.Sub(files, "examples/shared")
	if err != nil {
		return "", err
	}
	return dir, os.CopyFS(filepath.Join(root, "shared"), shared)
}

func command(dir, exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", exe, err)
	}
	return nil
}

func checkout(work, repo, revision string) (string, error) {
	dir := filepath.Join(work, repo)
	if err := command(work, "git", "init", "-q", dir); err != nil {
		return "", err
	}
	if err := command(dir, "git", "fetch", "-q", "--depth", "1", "https://github.com/syumai/"+repo+".git", revision); err != nil {
		return "", err
	}
	return dir, command(dir, "git", "checkout", "-q", "--detach", revision)
}

func rails(work, root string) error {
	base := os.Getenv("RAILS_ROOT")
	if base == "" {
		repo, err := checkout(work, "go-ruby-examples", "6b7625596c7312e829b29d6cbd07fa46ffad0b18")
		if err != nil {
			return err
		}
		if err := command(repo, "python3", "fetch.py"); err != nil {
			return err
		}
		base = filepath.Join(repo, "app")
		if err := os.CopyFS(filepath.Join(base, "rails"), os.DirFS(filepath.Join(repo, "rails"))); err != nil {
			return err
		}
	}
	for _, name := range []string{"rails", "rails_gems", "rails_support", "vendor"} {
		if err := copyTree(os.DirFS(filepath.Join(base, name)), filepath.Join(root, name)); err != nil {
			return err
		}
	}
	return nil
}

func laravel(work, root string) error {
	base := os.Getenv("LARAVEL_ROOT")
	if base == "" {
		repo, err := checkout(work, "go-php-examples", "f0ff7fab8a4aa1ce611e07ee23a845908c43cffe")
		if err != nil {
			return err
		}
		base = filepath.Join(repo, "laravel")
		if err := command(base, "composer", "install", "--no-dev", "--no-plugins", "--no-scripts", "--prefer-dist", "--no-interaction"); err != nil {
			return err
		}
	}
	for _, name := range []string{"app", "bootstrap", "public", "resources", "routes", "vendor", "config"} {
		source := filepath.Join(base, name)
		if _, err := os.Stat(source); name == "config" && os.IsNotExist(err) {
			continue
		}
		if err := copyTree(os.DirFS(source), filepath.Join(root, name)); err != nil {
			return err
		}
	}
	if err := copyFile(os.DirFS(base), "composer.json", filepath.Join(root, "composer.json")); err != nil {
		return err
	}
	views := filepath.Join(root, "storage", "framework", "views")
	if err := os.MkdirAll(views, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(views, ".keep"), nil, 0600)
}

// Copy regular files only. Bundled application files replace starter files.
// Never reproduce a symlink that an overlay write could follow out of the tree.
func copyTree(src fs.FS, dest string) error {
	return fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		path := filepath.Join(dest, filepath.FromSlash(name))
		if d.IsDir() {
			return os.MkdirAll(path, 0700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported file %q", name)
		}
		if strings.HasPrefix(d.Name(), ".env.") {
			return nil
		}
		return copyFile(src, name, path)
	})
}
func copyFile(src fs.FS, name, dest string) error {
	data, err := fs.ReadFile(src, name)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0600)
}
