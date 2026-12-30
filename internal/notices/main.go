// Command notices refreshes distribution texts from the pinned Go modules.
// Run from the repository root and review the resulting diff before release.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type module struct{ Path, Version, Dir string }

var modules = map[string]module{}

func goCommand(args ...string) []byte {
	cmd := exec.Command("go", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	return out
}

func read(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return b
}

type notice struct{ bytes.Buffer }

func (n *notice) include(name string, patterns ...string) {
	m := modules[name]
	if m.Dir == "" {
		log.Fatalf("missing module %s", name)
	}
	for _, pattern := range patterns {
		paths, err := filepath.Glob(filepath.Join(m.Dir, pattern))
		if err != nil || len(paths) == 0 {
			log.Fatalf("cannot find %s in %s", pattern, m.Dir)
		}
		for _, path := range paths {
			file, err := filepath.Rel(m.Dir, path)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Fprintf(n, "\n==== %s %s / %s ====\n\n%s\n", name, m.Version, filepath.ToSlash(file), read(path))
		}
	}
}

func main() {
	goCommand("mod", "download")
	dec := json.NewDecoder(bytes.NewReader(goCommand("list", "-m", "-json", "all")))
	for dec.More() {
		var m module
		if err := dec.Decode(&m); err != nil {
			log.Fatal(err)
		}
		modules[m.Path] = m
	}
	var common, cli, pl, py, js, php, rb notice
	root := runtime.GOROOT()
	if _, err := os.Stat(filepath.Join(root, "LICENSE")); err != nil {
		root = filepath.Dir(root)
	}
	common.WriteString("Go standard library\n\n")
	common.Write(read(filepath.Join(root, "LICENSE")))
	common.include("github.com/egoist/mygo", "LICENSE", "internal/shader/LICENSE")
	for _, name := range []string{"github.com/ebitengine/purego", "golang.org/x/net", "golang.org/x/text", "golang.org/x/sys"} {
		common.include(name, "LICENSE")
	}
	cli.include("github.com/evanw/esbuild", "LICENSE.md")
	pl.WriteString("Perl 5 and its translated interpreter are available under the Artistic License or GPL version 1 or later.\n")
	for _, name := range []string{"github.com/goccy/go-perl", "github.com/goccy/perlwasm2go"} {
		pl.include(name, "LICENSE", "LICENSE-ARTISTIC", "LICENSE-GPL")
	}
	py.include("github.com/goccy/go-python", "LICENSE", "LICENSE-PSF")
	py.include("github.com/goccy/pythonwasm2go", "LICENSE")
	const engine = "github.com/goccy/spidermonkeywasm2go"
	fmt.Fprintf(&js, "SpiderMonkey is copyright the Mozilla project and its contributors.\nThe translated engine is distributed under MPL 2.0. Source for this version is available at\nhttps://%s/tree/%s\n", engine, modules[engine].Version)
	for _, name := range []string{"github.com/goccy/go-spidermonkey", "github.com/andybalholm/brotli", "golang.org/x/crypto", engine} {
		js.include(name, "LICENSE")
	}
	php.WriteString(`This product includes PHP software, freely available from https://www.php.net/.
This product includes GNU MP (LGPL 3.0 or later), GNU libiconv (LGPL 2.1
or later), libmbfl and libbcmath. See the component licenses and distribution
guide below for source and relinking requirements.
Portions of this software are copyright © 2026 The FreeType Project
(https://freetype.org). All rights reserved. This software is based in
part on the work of the FreeType Team.
`)
	php.include("github.com/syumai/go-php", "LICENSE", "DISTRIBUTION.md")
	php.include("github.com/syumai/phpwasm2go", "LICENSE", "THIRD_PARTY_NOTICES", "php-wasi.sha256")
	const ruby = "github.com/syumai/go-ruby"
	const vm = "github.com/syumai/rubywasm2go"
	rb.Write(goCommand("run", "-trimpath", "-gcflags="+vm+"/...=-N -l", "-gcflags="+vm+"/p13=-l", "internal/notices/ruby.go", modules[ruby].Version))
	if err := os.MkdirAll("notices", 0755); err != nil {
		log.Fatal(err)
	}
	for name, n := range map[string]*notice{"common": &common, "cli": &cli, "pl": &pl, "py": &py, "js": &js, "php": &php, "rb": &rb} {
		if err := os.WriteFile(filepath.Join("notices", name+".txt"), n.Bytes(), 0644); err != nil {
			log.Fatal(err)
		}
	}
}
