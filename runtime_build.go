package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func prepareWeb(dir, engine string, spec buildSpec) (string, error) {
	setup := ""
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
		setup = "closeWeb, err := mountWeb(); if err != nil { log.Fatal(err) }; defer closeWeb()"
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
