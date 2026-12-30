---
title: Runtime permissions
description: Configure host resources for each embedded interpreter, plus clipboard and shell access.
---

Set `mygobind.permissions` in a [project configuration](/configuration). Permissions are embedded in the executable. Environment **values** and file contents are read on the machine running the app.

```json
{
  "name": "Reader",
  "mygobind": {
    "entry": "reader.js",
    "permissions": {
      "env": ["LANG"],
      "fs": { "root": "/Users/me/ReaderData", "write": false },
      "resolve": ["api.example.com"],
      "dial": [{ "network": "tcp", "host": "api.example.com", "port": 443 }],
      "clipboard": ["write"],
      "shell": ["OpenExternal"]
    }
  }
}
```

Replace the example directory and host with the resources your app actually needs. Leave out unused permissions. An unsupported capability causes a build error.

## Runtime coverage

| Permission | JS / TS | Python | Perl | PHP | Ruby |
| --- | --- | --- | --- | --- | --- |
| env, stdin, stdout, stderr | Yes | Yes | Yes | Yes | Yes |
| fs | Guest / | Guest /host | Guest /host | Guest / | Snapshot / or writable /data |
| resolve, dial | Yes | Yes | Yes | No | No |
| listen | Yes | No | No | No | No |
| exec | Yes | Yes | No | No | No |
| webTemp | No | No | No | With webRoot | No |
| clipboard, shell | Yes | Yes | Yes | Yes | Yes |

**Defaults** expose no host directory or inherited environment variables. Host stdin, DNS, sockets, subprocesses, clipboard and shell calls start disabled. Guest output and diagnostics are forwarded unless disabled.

## Temporary PHP application files

For a PHP project with `webRoot`, setting `mygobind.permissions.webTemp` to true creates a private directory under the OS temporary directory. The host extracts the bundled application there. PHP requests can read, change and delete files in that copy, including the application code. This enables the [Laravel example](/frameworks) to share SQLite data and Blade caches. It grants no access to the project source directory or the desktop entry’s filesystem mount.

The default is false. With the default each PHP request starts from the original bundle. Temporary files are removed on normal shutdown and may survive crashes or forced termination. Use trusted code and avoid sensitive data in the sample.

## Hono and other web workers

The optional `webEntry` runs in a separate SpiderMonkey instance with no MyGo bridge. The worker inherits stdout and stderr settings only. Files, host environment, subprocesses and outbound connections stay unavailable even if you grant those permissions to the desktop entry. The optional `clientEntry` runs in the WebView. It has browser APIs and separate network access. Desktop permissions do not restrict browser requests. The client bundler rejects imports of `mygobind`. Keep secrets and native actions in the desktop entry. Treat client input as untrusted when handling requests or navigation.

## Environment and streams

- `env` lists exact host variable names. Missing variables stay absent. Use process.env, os.environ, ENV, %ENV or getenv in the corresponding language.
- `stdin: true` connects host standard input. Set `stdout` or `stderr` to false to discard that stream from the guest. Host errors can still appear on stderr.

## Files

`fs.root` names an existing absolute directory on the target OS. Choose a dedicated data directory. The filesystem root itself is rejected. By default the guest can read the directory without modifying host files. Set `write: true` to allow changes and deletions within it.

- SpiderMonkey uses go-spidermonkey's Node compatibility layer. Import supported built-ins such as `node:fs`. TypeScript users can install @types/node for editor support.
- Python and Perl use their private standard libraries and a host mount at `/host`. For example, open `/host/input.txt` in Python or Perl and `/input.txt` in JavaScript or PHP.
- Ruby copies regular files into guest / by default. With write enabled, the directory is mounted at /data instead. The separate Rack guest has its own bundled files.
- PHP's read-only mode copies regular files into private memory at startup. Changes stay in memory. Symlinks and special files in the snapshot are unsupported. Write mode uses go-php's writable Root mount.

## Network

`resolve` lists exact names accepted by the resolver. `dial` specifies exact network, requested host and port combinations. When the runtime uses a literal IP, grant that IP as the host. Some APIs such as Python's socket.create_connection also call the resolver for numeric addresses. Include those strings in resolve when needed. A hostname grant trusts the IPs returned by DNS.

`listen` accepts exact local IP addresses and ports for SpiderMonkey. For example, grant a local TCP server with `[{"network":"tcp","host":"127.0.0.1","port":8080}]`. Supported transports depend on the runtime. There are no wildcards.

## Subprocesses

`exec` is an array of exact command vectors. For example, `[["/bin/echo","hello"]]` permits only that absolute executable path and argument list. A child runs with host privileges. Its working directory, environment and subsequent actions are outside the runtime file and network checks. Treat any exec grant as highly privileged.

The embedded Perl filesystem keeps its standard library in memory. Perl's native exec hook requires a host-root filesystem, so this configuration rejects exec for Perl. Neither PHP nor Ruby exposes the corresponding hooks.

## Clipboard and shell

The Go host checks every Clipboard and Shell call, including direct calls to the bridge. These are the only MyGo modules gated by mygobind.

- `clipboard: ["read"]` covers reads, format queries and change notifications. `["write"]` covers writes, clearing and flushing. Combine both only when needed.
- `shell` takes case-sensitive method names from the [API reference](/api#shell), without the Shell prefix. OpenExternal, OpenPath, LaunchApp and TrashItem are separate grants. Each permits **all arguments**, including URL schemes and paths.
- For a single method, use `mygobind run --allow Clipboard.WriteText hello.py` or `mygobind build --allow Clipboard.WriteText -o hello hello.py`. Run `mygobind methods` for the full list. Other MyGo methods require no grant in experimental.9.

## Trust boundary

Use trusted scripts and content. This is an experimental API policy. It does not isolate the process. Other MyGo APIs, including file dialogs, page loading, native application settings and login registration, remain available. The WebView has its own network, storage and browser permissions. Use OS-level isolation where required.
