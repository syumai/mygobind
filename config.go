package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/syumai/mygobind/internal/policy"
)

// Project fields follow MyGo. Keep guest-specific policy separate from the
// Go package ("main") and platform manifest permissions.
type project struct {
	Name    string          `json:"name"`
	Version string          `json:"version"`
	Out     string          `json:"out"`
	Binding json.RawMessage `json:"mygobind"`
}
type bindingConfig struct {
	ClientEntry string             `json:"clientEntry"`
	WebEntry    string             `json:"webEntry"`
	WebRoot     string             `json:"webRoot"`
	Entry       string             `json:"entry"`
	Permissions policy.Permissions `json:"permissions"`
}
type buildSpec struct {
	webEntry, clientEntry        string
	webRoot                      string
	input, output, name, version string
	permissions                  policy.Permissions
	grants                       []string
}

func validatePermission(name string) error {
	if name == "" || strings.ContainsAny(name, "\r\n") || !strings.Contains("\n"+methodList, "\n"+name+"\n") {
		return fmt.Errorf("unknown permission %q (see mygobind methods)", name)
	}
	return nil
}

func projectFile(root string) (string, error) {
	var found string
	for _, name := range []string{"mygo.json", "mygo.config.ts"} {
		path := filepath.Join(root, name)
		_, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if found != "" {
			return "", fmt.Errorf("keep only one of mygo.json and mygo.config.ts in %s", root)
		}
		found = path
	}
	if found == "" {
		return "", fmt.Errorf("no mygo.json or mygo.config.ts in %s", root)
	}
	return found, nil
}

// A script argument never implicitly discovers or executes project code.
func resolveBuild(command, arg, config, output string, grants []string) (buildSpec, error) {
	var spec buildSpec
	if config != "" && arg != "" {
		return spec, fmt.Errorf("use either --config or an input path")
	}
	if config == "" && arg != "" {
		info, err := os.Stat(arg)
		if err != nil {
			return spec, err
		}
		if !info.IsDir() {
			return buildSpec{input: arg, output: output, grants: grants}, nil
		}
	}
	if config == "" {
		if arg == "" {
			arg = "."
		}
		file, err := projectFile(arg)
		if err != nil {
			return spec, err
		}
		config = file
	}
	file, err := filepath.Abs(config)
	if err != nil {
		return spec, err
	}
	var data []byte
	switch filepath.Ext(file) {
	case ".json":
		data, err = os.ReadFile(file)
	case ".ts":
		data, err = loadTypeScriptConfig(file, command)
	default:
		return spec, fmt.Errorf("expected a .json or .ts configuration file")
	}
	if err != nil {
		return spec, fmt.Errorf("%s: %w", file, err)
	}
	spec, err = parseProject(filepath.Dir(file), data)
	if err != nil {
		return spec, fmt.Errorf("%s: %w", file, err)
	}
	if grants != nil {
		spec.permissions.Clipboard = nil
		spec.permissions.Shell = nil
		spec.grants = grants
	}
	if output != "" {
		spec.output = output
	}
	return spec, nil
}

func parseProject(root string, data []byte) (buildSpec, error) {
	var spec buildSpec
	var cfg project
	if err := json.Unmarshal(data, &cfg); err != nil {
		return spec, err
	}
	if len(cfg.Binding) == 0 {
		return spec, fmt.Errorf("missing mygobind.entry")
	}
	var binding bindingConfig
	dec := json.NewDecoder(bytes.NewReader(cfg.Binding))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&binding); err != nil {
		return spec, fmt.Errorf("mygobind: %w", err)
	}
	if !filepath.IsLocal(binding.Entry) {
		return spec, fmt.Errorf("mygobind.entry must be a project-relative script path")
	}
	lang, ok := langs[strings.ToLower(filepath.Ext(binding.Entry))]
	if !ok {
		return spec, fmt.Errorf("unsupported script %q", binding.Entry)
	}
	if binding.Permissions.WebTemp && (binding.WebRoot == "" || lang.engine != "php") {
		return spec, fmt.Errorf("webTemp requires a PHP entry with webRoot")
	}
	if err := binding.Permissions.Validate(lang.engine, strings.Fields(methodList)); err != nil {
		return spec, fmt.Errorf("mygobind.permissions: %w", err)
	}
	if cfg.Name == "" {
		cfg.Name = filepath.Base(root)
	}
	if !filepath.IsLocal(cfg.Name) || strings.ContainsAny(cfg.Name, "/\\\x00") || cfg.Name == "." {
		return spec, fmt.Errorf("invalid app name %q", cfg.Name)
	}
	if cfg.Version == "" {
		cfg.Version = "0.1.0"
	}
	if cfg.Out == "" {
		cfg.Out = "dist"
	}
	if !filepath.IsLocal(cfg.Out) {
		return spec, fmt.Errorf("out must be a project-relative directory")
	}
	exe := cfg.Name
	if windowsTarget() {
		exe += ".exe"
	}
	var web, worker, client string
	for _, module := range []struct {
		key, entry string
		dest       *string
	}{
		{"webEntry", binding.WebEntry, &worker},
		{"clientEntry", binding.ClientEntry, &client},
	} {
		if module.entry == "" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(module.entry))
		if lang.engine != "js" || !filepath.IsLocal(module.entry) || (ext != ".js" && ext != ".ts" && ext != ".jsx" && ext != ".tsx") || binding.WebRoot != "" {
			return spec, fmt.Errorf("%s requires a project-relative JS, TS, JSX or TSX module and a JS or TS desktop entry without webRoot", module.key)
		}
		*module.dest = filepath.Join(root, module.entry)
	}
	if binding.WebRoot != "" {
		if (lang.engine != "ruby" && lang.engine != "php") || !filepath.IsLocal(binding.WebRoot) || filepath.Clean(binding.WebRoot) == "." {
			return spec, fmt.Errorf("webRoot requires a dedicated project subdirectory and a Ruby or PHP entry")
		}
		web = filepath.Join(root, binding.WebRoot)
		resolved, err := filepath.EvalSymlinks(web)
		if err != nil {
			return spec, err
		}
		projectRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			return spec, err
		}
		rel, err := filepath.Rel(projectRoot, resolved)
		if err != nil || rel == "." || !filepath.IsLocal(rel) {
			return spec, fmt.Errorf("webRoot must resolve inside the project")
		}
		web = resolved
	}
	return buildSpec{webEntry: worker, clientEntry: client, webRoot: web, input: filepath.Join(root, binding.Entry), output: filepath.Join(root, cfg.Out, exe), name: cfg.Name, version: cfg.Version, permissions: binding.Permissions}, nil
}

// As with MyGo, TypeScript configuration is trusted build-time code. Use a
// separate output file so console output cannot change the serialized policy.
func loadTypeScriptConfig(file, command string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "mygobind-config-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	result := filepath.Join(dir, "config.json")
	var cmd *exec.Cmd
	if path, err := exec.LookPath("bun"); err == nil {
		cmd = exec.Command(path, "run", "-")
	} else if path, err := exec.LookPath("node"); err == nil {
		cmd = exec.Command(path, "--experimental-strip-types", "--input-type=module", "-")
	} else {
		return nil, fmt.Errorf("TypeScript config requires Bun or Node.js with TypeScript support")
	}
	cmd.Dir = filepath.Dir(file)
	cmd.Env = append(os.Environ(), "MYGO_CONFIG_FILE="+file, "MYGO_CONFIG_COMMAND="+command, "MYGO_CONFIG_OUT="+result)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	cmd.Stdin = strings.NewReader(`
import {pathToFileURL} from "node:url";
import {writeFileSync} from "node:fs";
const imported = await import(pathToFileURL(process.env.MYGO_CONFIG_FILE).href);
const config = await imported.default;
const value = typeof config === "function" ? await config({command:process.env.MYGO_CONFIG_COMMAND}) : config;
writeFileSync(process.env.MYGO_CONFIG_OUT, JSON.stringify(value));
`)
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return os.ReadFile(result)
}
