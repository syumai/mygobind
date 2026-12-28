---
title: Build your first desktop app
description: Turn a Python, JavaScript, TypeScript, Perl, Ruby or PHP script into a desktop executable with MyGo.
---

**Experimental.** APIs and permissions may change. See the [MIT license](https://github.com/syumai/mygobind/blob/main/LICENSE) and [runtime distribution checklist](/distribution).

**mygobind** packages your script, one embedded interpreter and [MyGo](https://github.com/egoist/mygo) into a single executable. The script controls native windows, dialogs and the clipboard. The operating system's WebView renders your HTML.

## Build the CLI

With Go 1.27.5 or newer, build from the [source repository](https://github.com/syumai/mygobind).

```sh
git clone https://github.com/syumai/mygobind.git
cd mygobind
go build -o mygobind .
```

Keep Go on your development machine. The first app build downloads Go modules and compiles the interpreter. Later builds reuse the Go build cache. People running the finished app need the system WebView and no separate language installation.

## Open a window

Save this as `hello.py`. The host starts the event loop and runs your script once MyGo is ready.

```python
import mygobind as mygo

window = mygo.new_window({"Title": "Notes", "Width": 500, "Height": 320})
mygo.page_load_html(window, """
  <style>body { font: 18px system-ui; margin: 2em }</style>
  <h1>Notes</h1>
  <p contenteditable>Type your first note here.</p>
""", "")
```

Launch the script directly.

```sh
./mygobind run hello.py
```

To keep an executable for later, build it separately. On macOS you can launch it as follows.

```sh
./mygobind build -o notes hello.py
./notes
```

Closing the last window normally quits the app. This example keeps edits in the page until the window closes. See [Build and run examples](/examples) for all six runtimes and the three desktop web apps.

## Run your own project

With the CLI on your PATH, use `mygobind run` in the directory containing `mygo.json` or `mygo.config.ts`. You can also supply a directory or an explicit configuration file.

```sh
mygobind run
mygobind run ./project
mygobind run --config ./project/local.json
mygobind run --allow Clipboard.WriteText ./project -- --mode preview
```

Place CLI flags before the input path. The app receives everything after `--` through the MyGo arguments API, such as `mygo.args()` in Python. The app inherits your working directory and terminal. The CLI removes its temporary executable when the app exits and leaves the configured output directory untouched.

Both commands use the same project permissions. Passing a script path directly skips project configuration, including its grants.

## Command line

```text
mygobind run [--allow Method,Method] [script | project-dir | --config file] [-- app-args...]
mygobind build [project-dir]
mygobind build --config path/to/mygo.json
mygobind build [--allow Method,Method] [-o output] script.{pl,js,ts,py,php,rb}
```

Use [project configuration](/configuration) to save the entry point, output directory and [permissions](/permissions). Clipboard and shell methods need an explicit grant. The extension selects the runtime. For standalone scripts built with `build` and no `-o`, the output uses the input's base name in the current directory, plus `.exe` on Windows. JavaScript and TypeScript bundle local imports and installed packages. See [frameworks](/frameworks) to bundle a Rails or Laravel application.

## Before distributing

Desktop integration has been exercised on macOS arm64. Test the executable on your target OS. Linux needs GTK 3 and WebKitGTK 4.1. Windows needs WebView2. Signing, installers and application bundles are separate steps.

Only build scripts you trust. A script can call native APIs such as clipboard, shell and file operations. Review the licenses and redistribution requirements of MyGo, the selected interpreter and its dependencies.
