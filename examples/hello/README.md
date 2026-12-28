# Hello in six languages

Each script opens a 500 × 320 native window and renders a greeting in the system WebView. You need Go 1.27.5 or newer and a desktop session. The builder supplies the bindings and interpreter. No language package installation is required.

## Try a bundled greeting

With mygobind installed, use `mygobind example run hello-py` from any directory. The other names are `hello-js`, `hello-ts`, `hello-rb`, `hello-php` and `hello-pl`. Replace `run` with `build` to save an executable in bin/.

## Build the CLI

Run all commands from the [repository root](../../).

```sh
go build -o bin/mygobind .
```

## Choose a script

Launch a script directly with `bin/mygobind run examples/hello/hello.py` or run the whole project with `bin/mygobind run examples/hello`. To keep the executable, use the build and launch commands in one row. Close the window to quit.

| Source | Build | Launch |
| --- | --- | --- |
| [JavaScript](hello.js) | `bin/mygobind build -o bin/hello-js examples/hello/hello.js` | `./bin/hello-js` |
| [TypeScript](hello.ts) | `bin/mygobind build -o bin/hello-ts examples/hello/hello.ts` | `./bin/hello-ts` |
| [Python](hello.py) | `bin/mygobind build -o bin/hello-py examples/hello/hello.py` | `./bin/hello-py` |
| [Ruby](hello.rb) | `bin/mygobind build -o bin/hello-rb examples/hello/hello.rb` | `./bin/hello-rb` |
| [PHP](hello.php) | `bin/mygobind build -o bin/hello-php examples/hello/hello.php` | `./bin/hello-php` |
| [Perl](hello.pl) | `bin/mygobind build -o bin/hello-pl examples/hello/hello.pl` | `./bin/hello-pl` |

Try changing the window title and the HTML heading in your script, then rebuild. The JavaScript greeting names SpiderMonkey, the embedded JS engine.

## Build with project settings

```sh
bin/mygobind build examples/hello
./examples/hello/dist/Hello
```

This reads [mygo.json](mygo.json), selects `hello.ts` and permits access to the LANG environment variable. To use a different language, change `mygobind.entry` to a filename in this directory. Passing a script path directly skips the configuration. The greetings need no host permissions.

[All examples](../) · [Language APIs](https://mygobind.syumai.dev/languages)
