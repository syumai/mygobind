package host

import (
	"context"
	"fmt"
	"sync"

	"github.com/egoist/mygo"
	"github.com/syumai/mygobind/internal/policy"
)

type Engine struct {
	Eval  func(string) error
	Close func()
	Post  func(func() error)
	Loop  func() error
}
type Factory func(context.Context, policy.Permissions, func(string) (string, error)) (*Engine, error)

// A native call may raise an event synchronously. Never wait for the
// interpreter from the UI thread, even when more events are queued.
type eventQueue struct {
	mu     sync.Mutex
	events []int
	wake   chan struct{}
}

func (q *eventQueue) push(id int) {
	q.mu.Lock()
	q.events = append(q.events, id)
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
}
func (q *eventQueue) dispatch(ctx context.Context, vm *Engine) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-q.wake:
			q.mu.Lock()
			batch := q.events
			q.events = nil
			q.mu.Unlock()
			for _, id := range batch {
				if err := vm.Eval(fmt.Sprintf("_mygobind_dispatch(%d);", id)); err != nil {
					return err
				}
			}
		}
	}
}

// Run keeps the main thread available for synchronous UI requests. Some
// interpreters execute their Go callbacks on a separate goroutine.
func Run(open Factory, library, source string, p policy.Permissions, grants []string) error {
	q := eventQueue{wake: make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var vm *Engine
	emit := func(id int) {
		if vm.Post == nil {
			q.push(id)
			return
		}
		vm.Post(func() error { return vm.Eval(fmt.Sprintf("_mygobind_dispatch(%d);", id)) })
	}
	vm, err := open(ctx, p, New(emit, p, grants...).Call)
	if err != nil {
		return err
	}
	defer vm.Close()
	if err = vm.Eval(library); err != nil {
		return fmt.Errorf("bindings: %w", err)
	}
	done := make(chan error, 1)
	started := false
	mygo.App.WhenReady(func() {
		started = true
		go func() {
			failure := vm.Eval(source)
			if failure == nil {
				if vm.Loop != nil {
					failure = vm.Loop()
				} else {
					failure = q.dispatch(ctx, vm)
				}
			}
			if ctx.Err() != nil {
				failure = nil
			} else if failure != nil {
				mygo.App.Quit()
			}
			done <- failure
		}()
	})
	err = mygo.App.Run()
	cancel()
	if started {
		if failure := <-done; failure != nil {
			return failure
		}
	}
	return err
}
