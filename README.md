# mygobind

**Experimental.** APIs and permissions may change. [Documentation](https://mygobind.syumai.dev) · [Examples and build instructions](examples/) · [MIT license](LICENSE)

Build a desktop application from a single Perl, JavaScript, TypeScript, Python, Ruby or PHP script. The executable embeds one interpreter, a generated binding library and [MyGo](https://github.com/egoist/mygo). The target machine uses its system WebView.

## Install and run

Install the CLI with Go 1.27.5 or newer. Add the Go bin directory to your PATH.

```sh
go install github.com/syumai/mygobind@v0.1.0-experimental.9
```

Run your own app from a directory containing `mygo.json` or `mygo.config.ts`. You can also specify a project directory, a config file or a standalone script.

```sh
mygobind run
mygobind run ./project
mygobind run --config ./project/local.json
mygobind run hello.ts -- --mode preview
```

`run` builds a temporary executable, launches it in the caller's working directory and removes it on exit. Arguments after `--` go to the app. Project runs use the same [permission settings](website/content/permissions.md) as builds. A script path skips project configuration. Use `mygobind build` to keep the executable.

## Run a bundled example

```sh
mygobind example list
mygobind example run hello-py
```

Use `mygobind example build -o bin/stockroom rails` to keep an executable. See the [example guide](examples/) for framework prerequisites. When editing the examples in this repository, use `go run . example run rails` to pick up your changes.

## Quick start

With Go 1.27.5 or later, from this directory:

```sh
go build -o bin/mygobind .
bin/mygobind build -o bin/hello examples/hello/hello.py
./bin/hello
```

```python
import mygobind as mygo

window = mygo.new_window({"title": "Python", "width": 500, "height": 320})
mygo.page_load_html(window, "<h1>Hello from Python</h1>")
```

| Example | Runtime | Generated library |
| --- | --- | --- |
| [Perl](examples/hello/hello.pl) | [go-perl](https://github.com/goccy/go-perl) | [MyGoBind.pm](bindings/MyGoBind.pm) |
| [JavaScript](examples/hello/hello.js) | [go-spidermonkey](https://github.com/goccy/go-spidermonkey) | [mygobind.js](bindings/mygobind.js) |
| [TypeScript](examples/hello/hello.ts) | esbuild and SpiderMonkey | [index.d.ts](bindings/index.d.ts) |
| [Python](examples/hello/hello.py) | [go-python](https://github.com/goccy/go-python) | [mygobind.py](bindings/mygobind.py) |
| [Ruby](examples/hello/hello.rb) | [go-ruby](https://github.com/syumai/go-ruby) | [mygobind.rb](bindings/mygobind.rb) |
| [PHP](examples/hello/hello.php) | [go-php](https://github.com/syumai/go-php) | [MyGoBind.php](bindings/MyGoBind.php) |

`mygobind build [--allow Method,Method] [-o output] script.{pl,js,ts,py,php,rb}` works outside the checkout. It runs Go in a temporary module using the embedded go.mod and go.sum. The first build needs access to Go modules. The script is evaluated at app startup. TypeScript is transpiled with esbuild. Run tsc separately for type checking. Other languages are parsed at app startup. JavaScript and TypeScript bundle local imports and installed modules. For other files, see the [framework guide](website/content/frameworks.md).

The host owns the app loop and loads the bindings before your script. Use the integer returned by newWindow as the first argument to Window and Page methods. Closing the last window normally quits. Call appQuit explicitly for tools without a window. See [values and events](website/content/events.md) and the [generated reference](website/content/api.md).

## Ruby and desktop web apps

Build `examples/hello/hello.rb` with `mygobind build -o hello-ruby examples/hello/hello.rb`. The builder fetches the pinned go-ruby module. Export runtime notices with `mygobind notices rb`.

The [Fieldnotes example](examples/hono) serves a multi-page Hono notebook at `app://localhost/`. Set `mygobind.webEntry` to the module exporting your Hono app. Add `mygobind.clientEntry` to bundle a WebView UI with the same `run` or `build` command.

```json
{
  "mygobind": {
    "entry": "main.ts",
    "webEntry": "web/app.ts",
    "clientEntry": "client/index.tsx"
  }
}
```

The [Hono Signals example](examples/hono/client/index.tsx) imports CSS, shares a limit with the worker and updates a preview as you type. Load `/client.js` with a deferred script and link `/client.css` from the worker HTML. Omit `webEntry` for a [client-only UI](website/content/frameworks.md) with an automatic `#app` container.

[Stockroom](examples/rails) uses Rails and Active Record for inventory management. [Wayfinder](examples/laravel) uses Laravel and Eloquent for walking itineraries. Both use SQLite. All three apps update the native title, open the print panel and confirm deletion with a native dialog. Data resets on quit.

Run `go run . example test` to fetch the sample apps, build standalone executables and test their WebViews. See the [framework guide](website/content/frameworks.md) for prerequisites and test coverage.

## JavaScript and TypeScript

Use `import mygo from "mygobind"` or named imports. The CLI provides the same module to both languages. For editor support and type checking, install the [experimental ESM package](https://github.com/syumai/mygobind/releases/tag/v0.1.0-experimental.9).

```sh
npm install https://github.com/syumai/mygobind/releases/download/v0.1.0-experimental.9/mygobind-0.1.0-experimental.9.tgz
```

The package needs the desktop host at runtime. See [examples for all six languages](https://mygobind.syumai.dev/languages).

## Permissions and distribution

Run `mygobind build` in a directory containing `mygo.json` or `mygo.config.ts`. Both follow MyGo project conventions and add a mygobind section. For the included example, run `bin/mygobind build examples/hello` and launch `./examples/hello/dist/Hello`.

```json
{
  "name": "Hello",
  "mygobind": {
    "entry": "hello.ts",
    "permissions": {
      "env": ["LANG"],
      "clipboard": ["write"],
      "shell": ["OpenExternal"]
    }
  }
}
```

Host directories, inherited environment, network and process access are disabled by default. Clipboard and shell operations require explicit grants. Other MyGo APIs and the WebView are outside this policy. See [project configuration](https://mygobind.syumai.dev/configuration) and [runtime permissions](https://mygobind.syumai.dev/permissions). Review TypeScript configuration before building because it runs on the host.

**Before shipping a binary**, read the [runtime license checklist](website/content/distribution.md). PHP includes LGPL libraries such as GNU MP and libiconv. Review source and relinking requirements. SpiderMonkey carries MPL 2.0 source obligations. Perl and Python have separate interpreter and standard library terms. Export notices with `mygobind notices py > THIRD-PARTY-NOTICES.txt`, substituting the target extension or `cli`. Refresh them with `go run ./internal/notices` after dependency changes.

Use trusted scripts only. The bridge provides access to native desktop functions including the clipboard and shell. Before redistributing a binary, review the licenses of its embedded dependencies. Desktop tests have been run on macOS arm64.

## Development

```sh
go generate ./...
go test ./...
go vet ./...
go test -tags desktop -count=1 -timeout=20m -run TestDesktop .
```

The [registry](internal/host/api.go) discovers compatible methods by reflection. The [generator](internal/generate/main.go) emits the five runtime libraries and TypeScript declarations and API reference. Regenerate after updating MyGo or the registry. See [generation](website/content/generation.md) for limits. The smoke test needs a desktop session. It compiles and starts each runtime, loads a hidden page, checks its DOM and quits.

## Documentation

The Blume site uses the Cloudflare CLI and a custom domain configured in [cloudflare.config.ts](website/cloudflare.config.ts).

```sh
cd website
npm ci
npm run dev
```

Run `npm run deploy:check` to validate links, build the static site and run `cf deploy dist --dry-run`. Run `npm run deploy` to publish to mygobind.syumai.dev.
