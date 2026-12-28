---
title: Build and run examples
description: Choose a sample, install its build tools and launch the desktop app.
---

Start with **Hello** to open your first window, or pick a framework to try a complete workflow. All examples use the system WebView. The commands below were tested on macOS arm64.

## Run without cloning

Install the CLI with Go 1.27.5 or newer and put the Go bin directory on your PATH.

```sh
go install github.com/syumai/mygobind@v0.1.0-experimental.8
mygobind example list
mygobind example run hello-py
```

Use `hello-js`, `hello-ts`, `hello-py`, `hello-rb`, `hello-php` or `hello-pl` for a greeting. The framework targets are `hono`, `rails` and `laravel`. Check their prerequisites below.

| Command | Result |
| --- | --- |
| `mygobind example run hono` | Build and launch a temporary app |
| `mygobind example build rails` | Save bin/rails in the current directory |
| `mygobind example build -o bin/walks laravel` | Choose the executable path |
| `mygobind example test hono rails` | Check two apps in hidden WebViews |
| `mygobind example test` | Check all three framework apps |

## Build from a checkout

Install Git and Go 1.27.5 or newer. Start a desktop session, then run these commands once.

```sh
git clone https://github.com/syumai/mygobind.git
cd mygobind
go build -o bin/mygobind .
```

Stay in the repository root for the commands below. The first build downloads dependencies and compiles the embedded interpreter. Later builds reuse the Go cache.

## Hello in six languages

The [Hello project](https://github.com/syumai/mygobind/tree/main/examples/hello) uses TypeScript by default. Build and launch it with its [project settings](/configuration).

```sh
bin/mygobind build examples/hello
./examples/hello/dist/Hello
```

To try another language, choose a row. The script path selects the interpreter and skips project settings. No separate interpreter installation is required.

| Language | Build | Launch |
| --- | --- | --- |
| JavaScript | `bin/mygobind build -o bin/hello-js examples/hello/hello.js` | `./bin/hello-js` |
| TypeScript | `bin/mygobind build -o bin/hello-ts examples/hello/hello.ts` | `./bin/hello-ts` |
| Python | `bin/mygobind build -o bin/hello-py examples/hello/hello.py` | `./bin/hello-py` |
| Ruby | `bin/mygobind build -o bin/hello-rb examples/hello/hello.rb` | `./bin/hello-rb` |
| PHP | `bin/mygobind build -o bin/hello-php examples/hello/hello.php` | `./bin/hello-php` |
| Perl | `bin/mygobind build -o bin/hello-pl examples/hello/hello.pl` | `./bin/hello-pl` |

Expect a 500 × 320 window with a greeting. Close it to quit. Edit the title or heading, rebuild and relaunch to see your changes. See [language examples](/languages) for the code behind each window.

## Desktop web apps

The first command in each example builds a reusable executable from the checkout, including your edits. **Run the second command to open the visible window.** No development server is needed. All three apps reset their data on quit.

### Fieldnotes · Hono

Install Node 24 and npm.

```sh
go run . example build hono
./bin/hono
```

Select **+ New note**, click **Show preview** and type to see the Hono Signals preview and character count update. Save a note and search for a word from its body. Open the result to print or edit it. [Fieldnotes source and build options](https://github.com/syumai/mygobind/tree/main/examples/hono)

### Stockroom · Rails

Install Python 3 to download and verify the pinned gems. You can build this sample without a local Ruby installation.

```sh
go run . example build rails
./bin/rails
```

Select **+ New item** and save an item with seven units. Edit it down to two units. Return to the inventory and select **Under 5 units** to find the item. [Stockroom source and build options](https://github.com/syumai/mygobind/tree/main/examples/rails)

### Wayfinder · Laravel

Install PHP 8.5 or 8.6 and Composer 2 on the build machine.

```sh
go run . example build laravel
./bin/laravel
```

Select **+ New walk**, enter an itinerary and set its duration to 30 minutes. Return to **All walks**, select **Up to 40 min** and open the walk to print it. [Wayfinder source and build options](https://github.com/syumai/mygobind/tree/main/examples/laravel)

## Test and customize

Run `./bin/rails --smoke`, `./bin/laravel --smoke` or `./bin/hono --smoke` to repeat a test without rebuilding. The tests use their own sample data, accept deletion automatically and generate a PDF in memory.

Each framework directory contains the desktop entry, a mygo.json configuration and a web directory. Use `go run . example build NAME` after editing. The command assembles the Rails and Laravel starters with their dependencies and shared assets. See the [framework integration guide](/frameworks) for the request handlers, storage and native actions.
