// Package policy defines the build-time permissions embedded in each app.
package policy

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Permissions struct {
	WebTemp   bool        `json:"webTemp,omitempty"`
	Env       []string    `json:"env,omitempty"`
	FS        *Filesystem `json:"fs,omitempty"`
	Stdin     bool        `json:"stdin,omitempty"`
	Stdout    *bool       `json:"stdout,omitempty"`
	Stderr    *bool       `json:"stderr,omitempty"`
	Resolve   []string    `json:"resolve,omitempty"`
	Dial      []Endpoint  `json:"dial,omitempty"`
	Listen    []Endpoint  `json:"listen,omitempty"`
	Exec      [][]string  `json:"exec,omitempty"`
	Clipboard []string    `json:"clipboard,omitempty"`
	Shell     []string    `json:"shell,omitempty"`
}
type Filesystem struct {
	Root  string `json:"root"`
	Write bool   `json:"write,omitempty"`
}
type Endpoint struct {
	Network string `json:"network"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
}

func (p Permissions) Validate(engine string, methods []string) error {
	if engine == "perl" && len(p.Exec) > 0 {
		return fmt.Errorf("Perl exec requires a host-root filesystem and is unavailable with the private standard library")
	}
	if (engine == "php" || engine == "ruby") && len(p.Resolve)+len(p.Dial)+len(p.Exec) > 0 {
		return fmt.Errorf("%s does not support resolve, dial or exec", engine)
	}
	if engine != "js" && len(p.Listen) > 0 {
		return fmt.Errorf("listen requires JavaScript or TypeScript")
	}
	for _, key := range p.Env {
		if key == "" || strings.ContainsAny(key, "*=\x00") {
			return fmt.Errorf("invalid environment key %q", key)
		}
	}
	if p.FS != nil {
		root := p.FS.Root
		if !filepath.IsAbs(root) || filepath.Dir(filepath.Clean(root)) == filepath.Clean(root) {
			return fmt.Errorf("fs.root must be an absolute directory below the filesystem root")
		}
	}
	for _, host := range p.Resolve {
		if !validHost(host) {
			return fmt.Errorf("invalid resolve host %q", host)
		}
	}
	for _, endpoints := range [][]Endpoint{p.Listen, p.Dial} {
		for _, e := range endpoints {
			if (e.Network != "tcp" && e.Network != "udp") || !validHost(e.Host) || e.Port < 1 || e.Port > 65535 {
				return fmt.Errorf("invalid endpoint %+v", e)
			}
		}
	}
	for _, e := range p.Listen {
		if net.ParseIP(e.Host) == nil {
			return fmt.Errorf("listen requires a literal IP address")
		}
	}
	for _, cmd := range p.Exec {
		if len(cmd) == 0 || !filepath.IsAbs(cmd[0]) || filepath.Clean(cmd[0]) != cmd[0] {
			return fmt.Errorf("exec requires an absolute executable path and exact arguments")
		}
	}
	for _, mode := range p.Clipboard {
		if mode != "read" && mode != "write" {
			return fmt.Errorf("unknown clipboard access %q", mode)
		}
	}
	for _, method := range p.Shell {
		if !slices.Contains(methods, "Shell."+method) {
			return fmt.Errorf("unknown shell operation %q", method)
		}
	}
	return nil
}
func validHost(host string) bool { return host != "" && !strings.ContainsAny(host, "*/ \t\r\n\x00") }
func (p Permissions) Environment() []string {
	var env []string
	for _, key := range p.Env {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}
func (p Permissions) Input() io.Reader {
	if p.Stdin {
		return os.Stdin
	}
	return nil
}
func (p Permissions) Output() io.Writer {
	if p.Stdout != nil && !*p.Stdout {
		return io.Discard
	}
	return os.Stdout
}
func (p Permissions) Errors() io.Writer {
	if p.Stderr != nil && !*p.Stderr {
		return io.Discard
	}
	return os.Stderr
}
func (p Permissions) CanResolve(host string) bool { return slices.Contains(p.Resolve, host) }
func (p Permissions) CanDial(network, host, ip string, port int) bool {
	if net.ParseIP(ip) == nil {
		return false
	}
	if host == "" {
		host = ip
	}
	return slices.Contains(p.Dial, Endpoint{network, host, port})
}
func (p Permissions) CanListen(network, addr string) bool {
	h, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	n, err := strconv.Atoi(port)
	return err == nil && slices.Contains(p.Listen, Endpoint{network, h, n})
}

// WASI supplies argv[0]. SpiderMonkey's child_process hook omits it.
func (p Permissions) CanExec(path string, argv []string) bool {
	return len(argv) > 0 && argv[0] == path && slices.ContainsFunc(p.Exec, func(cmd []string) bool { return slices.Equal(cmd, argv) })
}
func (p Permissions) CanSpawn(path string, args []string) bool {
	return p.CanExec(path, append([]string{path}, args...))
}

func (p Permissions) AllowsMethod(key string) bool {
	if name, ok := strings.CutPrefix(key, "Shell."); ok {
		return slices.Contains(p.Shell, name)
	}
	if name, ok := strings.CutPrefix(key, "Clipboard."); ok {
		switch name {
		case "AvailableFormats", "Formats", "OnChanged", "ReadFiles", "ReadFormat", "ReadHTML", "ReadImage", "ReadText":
			return slices.Contains(p.Clipboard, "read")
		case "Clear", "Flush", "WriteHTML", "WriteImage", "WriteText":
			return slices.Contains(p.Clipboard, "write")
		default:
			return false
		}
	}
	return true
}
