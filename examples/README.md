# Desktop examples

Start with [Hello](hello/) to open a native window in one of six languages. Choose a framework app to try page navigation, forms, native printing and deletion dialogs.

## Set up

Use Go 1.27.5 or newer and a desktop session with a system WebView. The commands below were tested on macOS arm64. Run them from the repository root. The initial build downloads dependencies and compiles the runtime, which can take several minutes.

```sh
git clone https://github.com/syumai/mygobind.git
cd mygobind
```

| Guide | Additional build tools | Build | Launch |
| --- | --- | --- | --- |
| [Hello in six languages](hello/) | None | `go run . build examples/hello` | `./examples/hello/dist/Hello` |
| [Fieldnotes · Hono](hono/) | Python 3, Node 24, npm | `./scripts/frameworks.sh hono` | `./bin/hono` |
| [Stockroom · Rails](rails/) | Python 3, Git | `./scripts/frameworks.sh rails` | `./bin/rails` |
| [Wayfinder · Laravel](laravel/) | Python 3, Git, Composer 2, PHP 8.5 or 8.6 | `./scripts/frameworks.sh laravel` | `./bin/laravel` |

The Hello project defaults to TypeScript. Its [guide](hello/) has commands for each language. The framework script builds the CLI, prepares the app, and runs a hidden WebView test before returning. Launch the resulting binary separately to interact with it. No development server is needed. **Sample data resets when you quit.**

## Where to make changes

Each framework directory has a desktop entry named `main.*`, a [project configuration](https://mygobind.syumai.dev/configuration) in `mygo.json` and a `web/` directory for the application. The Rails and Laravel examples also use the [shared styles and browser script](shared/). Rebuild after editing source files.

## Run all checks

```sh
./smoke.sh
./scripts/frameworks.sh rails hono laravel
```

The first command tests runtime permissions and WebView behavior for all six languages. The second builds and tests each framework app. Both require a desktop session. See the [runtime license checklist](https://mygobind.syumai.dev/distribution) before redistributing binaries.
