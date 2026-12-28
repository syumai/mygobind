package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/syumai/mygobind/internal/example"
)

// Keep generated files, installed packages and local app data out of the CLI.
//
//go:embed examples/hello/hello.* examples/hello/mygo.json examples/hono/*.ts examples/hono/package*.json examples/hono/mygo.json examples/hono/requests.jsonl examples/hono/web/*.ts
//go:embed examples/rails/main.rb examples/rails/mygo.json examples/rails/web examples/laravel/main.php examples/laravel/mygo.json examples/laravel/web examples/shared
var sampleFiles embed.FS

const exampleUsage = `Usage:
  mygobind example list
  mygobind example build [-o output] NAME
  mygobind example run NAME
  mygobind example test [hono | rails | laravel]...

Names: hello-js, hello-ts, hello-py, hello-rb, hello-php, hello-pl, hono, rails, laravel
Build writes bin/NAME by default. Run builds and launches a temporary executable.
Test checks all three framework apps by default. It requires a desktop session.`

var frameworks = []string{"hono", "rails", "laravel"}

func examples(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println(exampleUsage)
		return nil
	}
	op, names := args[0], args[1:]
	var output string
	switch op {
	case "list":
		if len(names) > 0 {
			return errors.New(exampleUsage)
		}
		fmt.Println("hello-js   JavaScript\nhello-ts   TypeScript\nhello-py   Python\nhello-rb   Ruby\nhello-php  PHP\nhello-pl   Perl\nhono       Fieldnotes (Node and npm)\nrails      Stockroom (Git and Python 3)\nlaravel    Wayfinder (Git, PHP and Composer)")
		return nil
	case "build", "run":
		flags := flag.NewFlagSet("example "+op, flag.ContinueOnError)
		flags.Usage = func() { fmt.Println(exampleUsage) }
		if op == "build" {
			flags.StringVar(&output, "o", "", "output executable")
		}
		if err := flags.Parse(names); err != nil {
			if err == flag.ErrHelp {
				return nil
			}
			return err
		}
		names = flags.Args()
		if len(names) != 1 {
			return errors.New(exampleUsage)
		}
	case "test":
		if len(names) == 0 {
			names = frameworks
		}
		if len(names) == 1 && (names[0] == "--help" || names[0] == "-h") {
			fmt.Println(exampleUsage)
			return nil
		}
	default:
		return errors.New(exampleUsage)
	}
	for _, name := range names {
		ext, hello := strings.CutPrefix(name, "hello-")
		if slices.Contains(frameworks, name) {
			continue
		}
		if _, ok := langs["."+ext]; !hello || !ok || op == "test" {
			return fmt.Errorf("unknown %s target %q\n%s", op, name, exampleUsage)
		}
	}
	for _, name := range names {
		if err := runExample(op, name, output); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func runExample(op, name, output string) error {
	work, err := os.MkdirTemp("", "mygobind-example-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	input, err := example.Prepare(sampleFiles, work, name, op == "test")
	if err != nil {
		return err
	}
	if output == "" {
		dir := work
		if op == "build" {
			dir = "bin"
		}
		output = filepath.Join(dir, name)
		if windowsTarget() {
			output += ".exe"
		}
	}
	spec, err := resolveBuild(input, "", output, nil)
	if err != nil {
		return err
	}
	if err := build(spec); err != nil {
		return err
	}
	if op == "build" {
		fmt.Println(output)
		return nil
	}
	if op == "run" {
		cmd := exec.Command(output)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}
	temp := filepath.Join(work, "temp")
	if err := os.Mkdir(temp, 0700); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, output, "--smoke")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "TMPDIR="+temp, "TMP="+temp, "TEMP="+temp)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	entries, err := os.ReadDir(temp)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "mygobind-php-") {
			return errors.New("temporary PHP application was not removed")
		}
	}
	fmt.Println(name, "WebView passed")
	return nil
}
