package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

func prepareWeb(dir, engine string, spec buildSpec) (string, error) {
	setup := ""
	wrap := "nil"
	if spec.clientEntry != "" {
		if err := prepareClient(dir, spec.clientEntry); err != nil {
			return "", err
		}
		wrap = "withClient"
		setup = `if err := mygo.Protocol.Handle("app", withClient(nil)); err != nil { return err }`
	}
	if spec.webEntry != "" {
		options := api.BuildOptions{EntryPoints: []string{spec.webEntry}, Bundle: true, Format: api.FormatESModule, Target: api.ES2022, Platform: api.PlatformBrowser}
		switch strings.ToLower(filepath.Ext(spec.webEntry)) {
		case ".jsx", ".tsx":
			options.JSX = api.JSXAutomatic
		}
		result := api.Build(options)
		if len(result.Errors) > 0 {
			return "", fmt.Errorf("webEntry: %s", strings.Join(api.FormatMessages(result.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}), ""))
		}
		if len(result.OutputFiles) != 1 {
			return "", fmt.Errorf("webEntry must produce a single JavaScript module")
		}
		if err := os.WriteFile(filepath.Join(dir, "worker.js"), result.OutputFiles[0].Contents, 0600); err != nil {
			return "", err
		}
		data, err := files.ReadFile("templates/js_web.go.txt")
		if err != nil {
			return "", err
		}
		if err = os.WriteFile(filepath.Join(dir, "js_web.go"), data, 0600); err != nil {
			return "", err
		}
		setup = "closeWeb, err := mountWorker(permissions, " + wrap + "); if err != nil { return err }; defer closeWeb()"
	}
	if spec.webRoot != "" {
		if err := packWeb(spec.webRoot, filepath.Join(dir, "web.zip")); err != nil {
			return "", err
		}
		for _, name := range []string{"web", engine + "_web"} {
			data, err := files.ReadFile("templates/" + name + ".go.txt")
			if err != nil {
				return "", err
			}
			if err = os.WriteFile(filepath.Join(dir, name+".go"), data, 0600); err != nil {
				return "", err
			}
		}
		setup = "closeWeb, err := mountWeb(permissions.WebTemp); if err != nil { return err }; defer closeWeb()"
	}
	return setup, nil
}

func packWeb(root, dest string) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	err = fs.WalkDir(r.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || d.Name() == ".env" || strings.HasPrefix(d.Name(), ".env.") || d.Name() == "master.key" {
			return fmt.Errorf("remove sensitive or special file from webRoot: %s", name)
		}
		src, err := r.Open(name)
		if err != nil {
			return err
		}
		defer src.Close()
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, src)
		return err
	})
	if err != nil {
		return err
	}
	return z.Close()
}
