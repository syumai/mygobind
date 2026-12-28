//go:build ignore

// Run through go run ./internal/notices with the same compiler settings as Ruby apps.
package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/syumai/go-ruby"
)

func main() {
	root := ruby.DistributionFiles()
	err := fs.WalkDir(root, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(root, name)
		if err != nil {
			return err
		}
		_, err = fmt.Printf("\n==== github.com/syumai/go-ruby %s / %s ====\n\n%s\n", os.Args[1], name, data)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}
}
