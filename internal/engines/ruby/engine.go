//go:build mygobind_ruby

package ruby

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	rt "github.com/syumai/go-ruby"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

// A Fiber yields one JSON request at a time. Hex transports UTF-8 safely
// through Session.Eval's Ruby inspect representation, independently of stdio.
func Open(ctx context.Context, p policy.Permissions, call func(string) (string, error)) (*host.Engine, error) {
	cfg := rt.Config{Env: p.Environment(), Stdin: p.Input()}
	if p.FS != nil {
		if p.FS.Write {
			cfg.DataDir = p.FS.Root
		} else {
			files, err := p.Files()
			if err != nil {
				return nil, err
			}
			defer files.Close()
			cfg.FS = files
		}
	}
	vm, err := rt.NewSession(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &host.Engine{Close: func() { vm.Close(context.Background()) }, Eval: func(code string) error {
		expr := fmt.Sprintf("$mygobind_task = Fiber.new { eval(['%x'].pack('H*').force_encoding('UTF-8'), TOPLEVEL_BINDING); nil }; $mygobind_task.resume", code)
		for {
			result, err := vm.Eval(ctx, "("+expr+")&.unpack1('H*')")
			if err != nil {
				return err
			}
			fmt.Fprint(p.Output(), result.Stdout)
			fmt.Fprint(p.Errors(), result.Stderr)
			if result.Exception != "" {
				return fmt.Errorf("Ruby: %s", result.Exception)
			}
			if result.Exited {
				return fmt.Errorf("Ruby exited with status %d", result.Status)
			}
			if result.Value == "nil" {
				return nil
			}
			request, err := hex.DecodeString(strings.Trim(result.Value, "\""))
			if err != nil {
				return err
			}
			value, err := call(string(request))
			var response []byte
			if err != nil {
				response, _ = json.Marshal([]any{nil, err.Error()})
			} else {
				response = []byte("[" + value + ",null]")
			}
			expr = fmt.Sprintf("$mygobind_task.resume(['%x'].pack('H*').force_encoding('UTF-8'))", response)
		}
	}}, nil
}
