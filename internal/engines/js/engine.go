package js

import (
	"context"
	"fmt"

	rt "github.com/goccy/go-spidermonkey"
	"github.com/syumai/mygobind/internal/host"
)

func Open(ctx context.Context, call func(string) (string, error)) (*host.Engine, error) {
	vm, err := rt.New(rt.Config{})
	if err != nil {
		return nil, err
	}
	err = vm.Global().DefineFunc("_mygobind_call", func(_ rt.Config, args []rt.Value) (rt.Value, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("expected one request")
		}
		s := args[0]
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
		if obj := r.Value; obj != nil && obj.IsObject() {
			obj.Object().Free()
		}
		if r.Error != nil {
			return r.Error
		}
		return nil
	}}, nil
}
