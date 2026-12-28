package host

import (
	"reflect"
	"strings"
	"testing"

	"github.com/syumai/mygobind/internal/policy"
)

func TestInvalidRequests(t *testing.T) {
	b := New(nil, policy.Permissions{})
	for _, tc := range []struct{ input, message string }{
		{`{"name":"App.Run"}`, "unknown method"},
		{`{"name":"NewWindow","args":[{"Widht":123}]}`, "unknown field"},
		{`{"name":"Window.SetTitle","args":[-1,"Oops"]}`, "closed or unknown"},
		{`{"name":"Page.LoadHTML","args":[]}`, "expected 3"},
		{`{"name":"App.SetName","args":[null]}`, "cannot be null"},
		{`{"name":"App.OnMemoryWarning","args":[-1]}`, "listener ID"},
	} {
		if _, err := b.Call(tc.input); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: got %v", tc.input, err)
		}
	}
}

func TestDefaultDeny(t *testing.T) {
	b := New(nil, policy.Permissions{})
	for name := range Methods() {
		if !strings.HasPrefix(name, "Shell.") && !strings.HasPrefix(name, "Clipboard.") {
			continue
		}
		_, err := b.Call(`{"name":"` + name + `","args":[]}`)
		if err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("failed to deny %s: %v", name, err)
		}
	}
}

func TestClipboardAndShellBridge(t *testing.T) {
	b := New(nil, policy.Permissions{Clipboard: []string{"write"}, Shell: []string{"OpenExternal"}})
	calls := 0
	// Substitute spies so tests never change the real clipboard or launch programs.
	for _, name := range []string{"Clipboard.ReadText", "Clipboard.WriteText", "Shell.OpenExternal", "Shell.OpenPath"} {
		b.methods[name] = Method{Fn: reflect.ValueOf(func() { calls++ })}
	}
	for name, allowed := range map[string]bool{"Clipboard.ReadText": false, "Clipboard.WriteText": true, "Shell.OpenExternal": true, "Shell.OpenPath": false} {
		_, err := b.Call(`{"name":"` + name + `","args":[]}`)
		if (err == nil) != allowed {
			t.Errorf("%s: %v", name, err)
		}
	}
	if calls != 2 {
		t.Fatalf("invoked %d protected methods", calls)
	}
}
