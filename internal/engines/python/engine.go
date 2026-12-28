package python

import (
	"context"
	"fmt"
	"os"

	rt "github.com/goccy/go-python"
	"github.com/syumai/mygobind/internal/host"
)

func Open(ctx context.Context, call func(string) (string, error)) (*host.Engine, error) {
	vm, err := rt.New(rt.Config{})
	if err != nil {
		return nil, err
	}
	err = vm.Bind("_mygobind_call", func(args []rt.Value, _ map[string]rt.Value) (rt.Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("expected one request")
		}
		s, err := rt.As[rt.StrValue](args[0])
		if err != nil {
			return nil, err
		}
		result, err := call(s.String())
		return rt.ValueOf(result), err
	})
	if err != nil {
		vm.Close()
		return nil, err
	}
	return &host.Engine{Close: func() { vm.Close() }, Eval: func(code string) error {
		r, err := vm.Eval(ctx, code)
		if err != nil {
			return err
		}
		fmt.Print(r.Stdout)
		fmt.Fprint(os.Stderr, r.Stderr)
		if r.Error != nil {
			return r.Error
		}
		return nil
	}}, nil
}
