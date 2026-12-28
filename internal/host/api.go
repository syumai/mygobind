package host

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/syumai/mygobind/internal/policy"
)

type Method struct {
	Fn    reflect.Value
	Event bool
}

var windowType = reflect.TypeFor[*mygo.Window]()
var pageType = reflect.TypeFor[*mygo.Page]()
var offType = reflect.TypeFor[func()]()
var errorType = reflect.TypeFor[error]()

// Methods is shared by the SDK generator and the runtime dispatcher.
func Methods() map[string]Method {
	m := map[string]Method{}
	add := func(name string, fn reflect.Value) {
		t := fn.Type()
		event := strings.Contains(name, ".On") && t.NumIn() > 0 && t.In(t.NumIn()-1) == offType && t.NumOut() == 1 && t.Out(0) == offType
		if t.IsVariadic() {
			return
		}
		for i := 0; i < t.NumIn(); i++ {
			a := t.In(i)
			if i == 0 && (a == windowType || a == pageType) || event && i == t.NumIn()-1 {
				continue
			}
			if !data(a) {
				return
			}
		}
		for i := 0; i < t.NumOut(); i++ {
			a := t.Out(i)
			if !data(a) && a != errorType && a != windowType && !(event && a == offType) && !(name == "Page.Eval" && a == reflect.TypeFor[any]()) {
				return
			}
		}
		m[name] = Method{fn, event}
	}
	for name, v := range map[string]any{"App": mygo.App, "Dialog": mygo.Dialog, "Clipboard": mygo.Clipboard, "Shell": mygo.Shell, "Screen": mygo.Screen, "Theme": mygo.Theme, "Dock": mygo.App.Dock, "Window": (*mygo.Window)(nil), "Page": (*mygo.Page)(nil)} {
		r := reflect.ValueOf(v)
		for i := 0; i < r.NumMethod(); i++ {
			method := r.Type().Method(i)
			if name == "Window" || name == "Page" {
				add(name+"."+method.Name, method.Func)
			} else {
				add(name+"."+method.Name, r.Method(i))
			}
		}
	}
	for _, s := range strings.Fields("App.Run App.Exit App.OnReady App.OnQuit App.SetDMABUFRenderer App.RequestSingleInstanceLock Window.SetThumbBar") {
		delete(m, s)
	}
	add("NewWindow", reflect.ValueOf(mygo.NewWindow))
	add("FocusedWindow", reflect.ValueOf(mygo.FocusedWindow))
	add("Args", reflect.ValueOf(func() []string { return os.Args[1:] }))
	return m
}
func data(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64, reflect.Struct:
		return true
	case reflect.Slice, reflect.Array:
		return data(t.Elem())
	}
	return false
}

type Bridge struct {
	methods     map[string]Method
	grants      []string
	permissions policy.Permissions
	emit        func(int)
	listeners   map[int]func()
}

func New(emit func(int), p policy.Permissions, grants ...string) *Bridge {
	return &Bridge{methods: Methods(), permissions: p, grants: grants, emit: emit, listeners: make(map[int]func())}
}

func (b *Bridge) Call(request string) (response string, err error) {
	var req struct {
		Name string
		Args []json.RawMessage
	}
	if err = json.Unmarshal([]byte(request), &req); err != nil {
		return "", err
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%v", p)
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", req.Name, err)
		}
	}()
	if req.Name == "Off" && len(req.Args) == 1 {
		var id int
		if err = json.Unmarshal(req.Args[0], &id); err != nil {
			return "", err
		}
		if off := b.listeners[id]; off != nil {
			off()
			delete(b.listeners, id)
		}
		return "null", nil
	}
	method, ok := b.methods[req.Name]
	if !ok {
		return "", fmt.Errorf("unknown method")
	}
	// Check the raw host request before decoding arguments or invoking MyGo.
	// Generated wrappers are conveniences. Guests can call the bridge directly.
	if !b.permissions.AllowsMethod(req.Name) && !slices.Contains(b.grants, req.Name) {
		return "", fmt.Errorf("permission denied by mygobind.permissions")
	}
	if req.Name == "Page.LoadHTML" && len(req.Args) == 2 {
		req.Args = append(req.Args, json.RawMessage(`""`))
	}
	t := method.Fn.Type()
	if len(req.Args) != t.NumIn() {
		return "", fmt.Errorf("expected %d arguments, got %d", t.NumIn(), len(req.Args))
	}
	in := make([]reflect.Value, t.NumIn())
	var listener int
	for i, raw := range req.Args {
		typ := t.In(i)
		switch typ {
		case windowType, pageType:
			var id int
			if err = json.Unmarshal(raw, &id); err != nil {
				return "", err
			}
			w := mygo.WindowByID(id)
			if w == nil {
				return "", fmt.Errorf("window %d is closed or unknown", id)
			}
			if typ == windowType {
				in[i] = reflect.ValueOf(w)
			} else {
				in[i] = reflect.ValueOf(w.Page())
			}
		case offType:
			if err = json.Unmarshal(raw, &listener); err != nil {
				return "", err
			}
			if listener <= 0 || b.listeners[listener] != nil {
				return "", fmt.Errorf("invalid listener ID")
			}
			in[i] = reflect.ValueOf(func() { b.emit(listener) })
		default:
			v := reflect.New(typ)
			d := json.NewDecoder(bytes.NewReader(raw))
			d.DisallowUnknownFields()
			if string(raw) == "null" {
				return "", fmt.Errorf("argument %d cannot be null", i+1)
			}
			if err = d.Decode(v.Interface()); err != nil {
				return "", fmt.Errorf("argument %d: %w", i+1, err)
			}
			in[i] = v.Elem()
		}
	}
	var values []any
	for _, v := range method.Fn.Call(in) {
		switch v.Type() {
		case errorType:
			if !v.IsNil() {
				return "", v.Interface().(error)
			}
		case windowType:
			if v.IsNil() {
				values = append(values, nil)
			} else {
				values = append(values, v.Interface().(*mygo.Window).ID())
			}
		case offType:
			b.listeners[listener] = v.Interface().(func())
			values = append(values, listener)
		default:
			values = append(values, v.Interface())
		}
	}
	var result any
	if len(values) == 1 {
		result = values[0]
	} else if len(values) > 1 {
		result = values
	}
	buf, err := json.Marshal(result)
	return string(buf), err
}
