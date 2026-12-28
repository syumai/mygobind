package host

import (
	"strings"
	"testing"
)

func TestInvalidRequests(t *testing.T) {
	b := New(nil, "NewWindow", "Window.SetTitle", "Page.LoadHTML", "App.SetName", "App.OnMemoryWarning")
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
	b := New(nil)
	for name := range Methods() {
		if name == "App.Quit" {
			continue
		}
		_, err := b.Call(`{"name":"` + name + `","args":[]}`)
		if err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("failed to deny %s: %v", name, err)
		}
	}
}
