package php

import (
	"context"
	"fmt"
	"strings"

	rt "github.com/syumai/go-php"
	"github.com/syumai/mygobind/internal/host"
	"github.com/syumai/mygobind/internal/policy"
)

func Open(ctx context.Context, p policy.Permissions, call func(string) (string, error)) (*host.Engine, error) {
	files, err := p.Files()
	if err != nil {
		return nil, err
	}
	cfg := rt.Config{Env: p.Environment(), Stdin: p.Input(), Stdout: p.Output(), Stderr: p.Errors()}
	if files != nil {
		if p.FS.Write {
			cfg.Root = p.FS.Root
		} else {
			cfg.FS = files
		}
	}
	vm, err := rt.New(cfg)
	if err != nil {
		files.Close()
		return nil, err
	}
	err = vm.Bind("_mygobind_call", func(_ context.Context, args []rt.Value) (rt.Value, error) {
		if len(args) != 1 {
			return rt.Value{}, fmt.Errorf("expected one request")
		}
		s, err := rt.As[string](args[0])
		if err != nil {
			return rt.Value{}, err
		}
		result, err := call(s)
		return rt.ValueOf(result), err
	})
	if err != nil {
		vm.Close()
		files.Close()
		return nil, err
	}
	return &host.Engine{Close: func() { vm.Close(); files.Close() }, Eval: func(code string) error {
		code = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(code), "<?php"), "?>")
		r, err := vm.Eval(ctx, code)
		if err != nil {
			return err
		}
		fmt.Fprint(p.Output(), r.Stdout)
		fmt.Fprint(p.Errors(), r.Stderr)
		if r.Error != nil {
			return r.Error
		}
		return nil
	}}, nil
}
