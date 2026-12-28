package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// Build independently of the desktop bridge and the optional fetch worker.
func prepareClient(dir, entry string) error {
	result := api.Build(api.BuildOptions{
		EntryPoints: []string{entry}, Bundle: true, Platform: api.PlatformBrowser, Format: api.FormatIIFE,
		JSX: api.JSXAutomatic, Target: api.ES2020, Outfile: filepath.Join(dir, "client.js"),
		Plugins: []api.Plugin{{Name: "desktop-boundary", Setup: func(build api.PluginBuild) {
			build.OnResolve(api.OnResolveOptions{Filter: `^mygobind(/|$)`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{}, fmt.Errorf("the mygobind bridge is only available in the desktop entry")
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return fmt.Errorf("clientEntry: %s", strings.Join(api.FormatMessages(result.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}), ""))
	}
	outputs := map[string][]byte{"client.css": nil}
	for _, f := range result.OutputFiles {
		name := filepath.Base(f.Path)
		if name != "client.js" && name != "client.css" {
			return fmt.Errorf("clientEntry: unexpected output %s", name)
		}
		outputs[name] = f.Contents
	}
	template, err := files.ReadFile("templates/client.go.txt")
	if err != nil {
		return err
	}
	outputs["client.go"] = template
	for name, data := range outputs {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			return err
		}
	}
	return nil
}
