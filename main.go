// Command mygobind compiles a desktop script with its embedded interpreter.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

//go:generate go run ./internal/generate
//go:embed LICENSE notices/*.txt go.mod go.sum internal/host/*.go internal/policy/*.go internal/engines/*/engine.go bindings/* templates/*
var files embed.FS

//go:embed bindings/methods.txt
var methodList string

type language struct{ engine, lib string }

var langs = map[string]language{".rb": {"ruby", "mygobind.rb"}, ".pl": {"perl", "MyGoBind.pm"}, ".py": {"python", "mygobind.py"}, ".ts": {"js", "mygobind.js"}, ".js": {"js", "mygobind.js"}, ".php": {"php", "MyGoBind.php"}}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() > 0 {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "mygobind:", err)
		os.Exit(1)
	}
}

const usage = `Experimental — usage:
  mygobind run [--allow Method,Method] [script | project-dir | --config file] [-- app-args...]
  mygobind build [--allow Method,Method] [-o output] [script | project-dir | --config file]
  mygobind example {list|build|run|test} [NAME...]
  mygobind methods
  mygobind notices {cli,pl,js,ts,py,php,rb}`

func run(args []string) error {
	if len(args) > 0 && args[0] == "example" {
		return examples(args[1:])
	}
	if len(args) == 2 && args[0] == "notices" {
		name := args[1]
		if _, ok := langs["."+name]; !ok && name != "cli" {
			return fmt.Errorf("unknown target %q", name)
		}
		if name == "ts" {
			name = "js"
		}
		for _, path := range []string{"LICENSE", "notices/common.txt", "notices/" + name + ".txt"} {
			data, err := files.ReadFile(path)
			if err != nil {
				return err
			}
			if _, err = fmt.Fprintln(os.Stdout, string(data)); err != nil {
				return err
			}
		}
		return nil
	}
	if len(args) == 1 && args[0] == "methods" {
		fmt.Print(methodList)
		return nil
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(usage)
		return nil
	}
	if len(args) == 0 || (args[0] != "build" && args[0] != "run") {
		return fmt.Errorf("%s", usage)
	}
	command := args[0]
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	var out string
	var appArgs []string
	if command == "build" {
		f.StringVar(&out, "o", "", "output executable")
	} else if i := slices.Index(args, "--"); i >= 0 {
		args, appArgs = args[:i], args[i+1:]
	}
	config := f.String("config", "", "project configuration (.json or .ts)")
	var grants []string
	f.Func("allow", "comma-separated MyGo methods (repeatable)", func(s string) error {
		for _, name := range strings.Split(s, ",") {
			name = strings.TrimSpace(name)
			if err := validatePermission(name); err != nil {
				return err
			}
			grants = append(grants, name)
		}
		return nil
	})
	f.Usage = func() { fmt.Println(usage) }
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if f.NArg() > 1 {
		return fmt.Errorf("%s", usage)
	}
	spec, err := resolveBuild(command, f.Arg(0), *config, out, grants)
	if err != nil {
		return err
	}
	if command == "run" {
		dir, err := os.MkdirTemp("", "mygobind-run-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		name := spec.name
		if name == "" {
			name = "app"
		}
		if windowsTarget() {
			name += ".exe"
		}
		spec.output = filepath.Join(dir, name)
		return buildAndRun(spec, appArgs)
	}
	return build(context.Background(), spec)
}

func buildAndRun(spec buildSpec, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := build(ctx, spec); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, spec.output, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func build(ctx context.Context, spec buildSpec) error {
	input, out := spec.input, spec.output
	ext := filepath.Ext(input)
	l, ok := langs[strings.ToLower(ext)]
	if !ok {
		return fmt.Errorf("unsupported extension %q", ext)
	}
	source, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	if l.engine == "js" {
		source, err = compileJS(input, source, strings.EqualFold(ext, ".ts"))
		if err != nil {
			return err
		}
	}
	if out == "" {
		out = strings.TrimSuffix(filepath.Base(input), ext)
		if windowsTarget() {
			out += ".exe"
		}
	}
	dest, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if st, err := os.Stat(dest); err == nil {
		for _, sourcePath := range []string{input, spec.webEntry, spec.clientEntry} {
			if sourcePath == "" {
				continue
			}
			original, err := os.Stat(sourcePath)
			if err != nil {
				return err
			}
			if st.IsDir() || os.SameFile(st, original) {
				return fmt.Errorf("choose an output file distinct from the source")
			}
		}
	}
	dir, err := os.MkdirTemp("", "mygobind-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err = prepare(dir, l, source, spec); err != nil {
		return err
	}
	buildArgs := []string{"build", "-mod=readonly", "-trimpath"}
	if l.engine == "ruby" {
		// Avoid expensive optimization of the large translated functions.
		// Keep the CRuby interpreter loop optimized for Rails startup.
		const vm = "github.com/syumai/go-ruby/internal/internal/wasm2go/"
		buildArgs = append(buildArgs, "-tags=mygobind_ruby", "-gcflags="+vm+"...=-N -l", "-gcflags="+vm+"p13=-l")
	}
	cmd := exec.CommandContext(ctx, "go", append(buildArgs, "-o", dest, ".")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func prepare(dir string, l language, source []byte, spec buildSpec) error {
	for _, file := range []string{"go.mod", "go.sum", "internal/policy/policy.go", "internal/policy/files.go", "internal/host/api.go", "internal/host/run.go", "internal/engines/" + l.engine + "/engine.go", "bindings/" + l.lib} {
		data, err := files.ReadFile(file)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, file)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "script"), source, 0600); err != nil {
		return err
	}
	permissions, err := json.Marshal(spec.permissions)
	if err != nil {
		return err
	}
	setup, err := prepareWeb(dir, l.engine, spec)
	if err != nil {
		return err
	}
	main := fmt.Sprintf(`package main
import (
 _ "embed"
 "encoding/json"
 "github.com/syumai/mygobind/internal/policy"
 "log"
 "github.com/egoist/mygo"
 "github.com/syumai/mygobind/internal/host"
 engine "github.com/syumai/mygobind/internal/engines/%s"
)
//go:embed bindings/%s
var library string
//go:embed script
var source string
func main(){if err:=run();err!=nil{log.Fatal(err)}}
func run()error{
 if name:=%q;name!=""{mygo.App.SetName(name)}
 if version:=%q;version!=""{mygo.App.SetVersion(version)}
 var permissions policy.Permissions
 if err:=json.Unmarshal([]byte(%q),&permissions);err!=nil{return err}
 %s
 return host.Run(engine.Open,library,source,permissions,%#v)
}
`, l.engine, l.lib, spec.name, spec.version, string(permissions), setup, spec.grants)
	return os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0600)
}

// Resolve local modules and installed packages relative to the entry script.
func compileJS(filename string, source []byte, ts bool) ([]byte, error) {
	loader := api.LoaderJS
	if ts {
		loader = api.LoaderTS
	}
	library, err := files.ReadFile("bindings/index.js")
	if err != nil {
		return nil, err
	}
	module := string(library)
	plugin := api.Plugin{Name: "mygobind", Setup: func(build api.PluginBuild) {
		build.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if strings.HasPrefix(args.Path, "node:") {
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			}
			if args.Path != "mygobind" {
				return api.OnResolveResult{}, nil
			}
			return api.OnResolveResult{Path: args.Path, Namespace: "embedded"}, nil
		})
		build.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "embedded"}, func(api.OnLoadArgs) (api.OnLoadResult, error) {
			return api.OnLoadResult{Contents: &module, Loader: api.LoaderJS}, nil
		})
	}}
	result := api.Build(api.BuildOptions{Stdin: &api.StdinOptions{Contents: string(source), ResolveDir: filepath.Dir(filename), Sourcefile: filename, Loader: loader}, Bundle: true, Write: false, Plugins: []api.Plugin{plugin}, Format: api.FormatIIFE, Target: api.ES2022})
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(api.FormatMessages(result.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}), ""))
	}
	return result.OutputFiles[0].Contents, nil
}

func windowsTarget() bool {
	return os.Getenv("GOOS") == "windows" || os.Getenv("GOOS") == "" && runtime.GOOS == "windows"
}
