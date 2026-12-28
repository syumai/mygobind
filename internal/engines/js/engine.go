package js

import (
	"context"
	"fmt"

	rt "github.com/goccy/go-spidermonkey"
	"github.com/goccy/go-spidermonkey/compat/nodejs"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

func Open(ctx context.Context, p policy.Permissions, call func(string) (string, error)) (*host.Engine, error) {
	files, err := p.Files()
	if err != nil {
		return nil, err
	}
	cfg := rt.Config{Env: p.Environment(), Stdin: p.Input(), Stdout: p.Output(), Stderr: p.Errors()}
	cfg.Resolve = p.CanResolve
	cfg.Dial = p.CanDial
	cfg.Listen = p.CanListen
	cfg.Exec = p.CanSpawn
	if files != nil {
		cfg.FS = files
	}
	vm, err := rt.New(cfg)
	if err != nil {
		files.Close()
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
		files.Close()
		return nil, err
	}
	node, err := nodejs.Install(vm)
	if err != nil {
		vm.Close()
		files.Close()
		return nil, err
	}
	loop := node.Web().Loop()
	return &host.Engine{Close: func() { node.Close(); vm.Close(); files.Close() },
		Post: loop.Post, Loop: func() error {
			loop.AddPending()
			defer loop.DonePending()
			return loop.Run(ctx)
		}, Eval: func(code string) error {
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
