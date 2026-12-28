# Fieldnotes · Hono

Fieldnotes is a searchable notebook. One embedded SpiderMonkey worker handles navigation and JSON requests at `app://localhost/`. Notes live in memory until you quit.

## Build and launch

You need Go 1.27.5 or newer, Node 24, npm and an active desktop session.

With the installed CLI, run `mygobind example run hono` from any directory. To build a reusable executable from this checkout, run these commands from the [repository root](../../).

```sh
go run . example build hono
./bin/hono
```

The builder installs locked dependencies in a temporary project. To run the full test, use `go run . example test hono`. It lists routes, checks [eight HTTP requests](requests.jsonl) with Hono CLI, builds the executable and runs the [WebView test](smoke.ts). To rerun just the desktop test, use `./bin/hono --smoke`.

## Try it

1. Select **+ New note**, enter a title and some notes, and select **Show preview**. Type more text to see the preview and character count update together. Select **Save note**.
2. Choose **Edit note**, add a distinctive word, and save.
3. Return to **Notebook**, search for that word and open the result.
4. Choose **Print note** to open the system print panel. Choose **Delete note** to try the native confirmation dialog.

## Change the app

[main.ts](main.ts) creates the native window. [mygo.json](mygo.json) selects [web/app.ts](web/app.ts) as the worker. Edit that file for routes, forms and storage. The WebView runs [client/index.tsx](client/index.tsx), which imports [style.css](client/style.css) and renders a small Hono JSX component with experimental `hono/jsx/signal` signals. The worker and client share [limits.ts](limits.ts).

The CLI bundles the client separately and serves `/client.js` and `/client.css` through the app protocol. The Hono CLI tests exercise the worker routes. The WebView test checks the bundled assets, reactive character count and preview. To run your edits from the repository root, install dependencies once and rerun the second command after changes.

```sh
npm ci --prefix examples/hono
go run . run examples/hono
```

To build directly without running the test suite, use the project directory so the CLI reads all three entry points.

```sh
npm ci --prefix examples/hono
go run . build -o bin/hono examples/hono
./bin/hono
```

[All examples](../) · [Hono integration guide](https://mygobind.syumai.dev/frameworks)
