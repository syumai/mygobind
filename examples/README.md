# Desktop examples

Start with [Hello](hello/) to open a native window in one of six languages. Choose a framework app to try page navigation, forms, native printing and deletion dialogs.

## Use the installed CLI

The CLI bundles all nine examples. Try a greeting with Go 1.27.5 or newer and a desktop session.

```sh
go install github.com/syumai/mygobind@v0.1.0-experimental.9
mygobind example list
mygobind example run hello-ts
```

Choose `hello-js`, `hello-ts`, `hello-py`, `hello-rb`, `hello-php`, `hello-pl`, `hono`, `rails` or `laravel`. Framework prerequisites are listed below.

- `mygobind example run rails` builds a temporary executable, launches it and cleans up on exit.
- `mygobind example build rails` saves `bin/rails`. Set the destination with `mygobind example build -o bin/stockroom rails`.
- `mygobind example test rails hono` checks selected frameworks in hidden windows. Omit the names to test all three.

## Build from source

Use Go 1.27.5 or newer and a desktop session with a system WebView. The commands below were tested on macOS arm64. Run them from the repository root. The initial build downloads dependencies and compiles the runtime, which can take several minutes.

```sh
git clone https://github.com/syumai/mygobind.git
cd mygobind
```

| Guide | Additional build tools | Build | Launch |
| --- | --- | --- | --- |
| [Hello in six languages](hello/) | None | `go run . build examples/hello` | `./examples/hello/dist/Hello` |
| [Fieldnotes · Hono](hono/) | Node 24, npm | `go run . example build hono` | `./bin/hono` |
| [Stockroom · Rails](rails/) | Python 3, Git | `go run . example build rails` | `./bin/rails` |
| [Wayfinder · Laravel](laravel/) | Git, Composer 2, PHP 8.5 or 8.6 | `go run . example build laravel` | `./bin/laravel` |

The Hello project defaults to TypeScript. Its [guide](hello/) has commands for each language. The framework build commands prepare the apps and save the executables in bin/. Launch the resulting binary separately to interact with it. No development server is needed. **Sample data resets when you quit.**

## Where to make changes

Each framework directory has a desktop entry named `main.*`, a [project configuration](https://mygobind.syumai.dev/configuration) in `mygo.json` and a `web/` directory for the application. The Rails and Laravel examples also use the [shared styles and browser script](shared/). Use `go run . example` from the repository root after editing source files. An installed CLI uses the examples bundled with its own version.

## Run all checks

```sh
go test -tags desktop -count=1 -timeout=20m -run TestDesktop .
go run . example test
```

The first command tests runtime permissions and WebView behavior for all six languages. The second builds and tests each framework app. Both require a desktop session. See the [runtime license checklist](https://mygobind.syumai.dev/distribution) before redistributing binaries.
