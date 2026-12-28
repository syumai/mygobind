package php

import (
	"context"
	"fmt"
	"os"
	"strings"

	rt "github.com/syumai/go-php"
	"github.com/syumai/mygobind/internal/host"
)

func Open(ctx context.Context, call func(string) (string, error)) (*host.Engine, error) {
	vm, err := rt.New(rt.Config{})
	if err != nil {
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
		return nil, err
	}
	return &host.Engine{Close: func() { vm.Close() }, Eval: func(code string) error {
		code = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(code), "<?php"), "?>")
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
