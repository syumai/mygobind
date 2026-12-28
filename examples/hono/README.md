# Fieldnotes · Hono

Fieldnotes is a searchable notebook. One embedded SpiderMonkey worker handles navigation and JSON requests at `app://localhost/`. Notes live in memory until you quit.

## Build and launch

From the [repository root](../../), use Go 1.27.5 or newer, Python 3, Node 24, npm and an active desktop session.

```sh
./scripts/frameworks.sh hono
./bin/hono
```

The script runs npm ci, lists routes, checks [eight HTTP requests](requests.jsonl) with Hono CLI, builds the executable and runs the [WebView test](smoke.ts). To rerun just the desktop test, use `./bin/hono --smoke`.

## Try it

1. Select **+ New note**, enter a title and some notes, then select **Save note**.
2. Choose **Edit note**, add a distinctive word, and save.
3. Return to **Notebook**, search for that word and open the result.
4. Choose **Print note** to open the system print panel. Choose **Delete note** to try the native confirmation dialog.

## Change the app

[main.ts](main.ts) creates the native window. [mygo.json](mygo.json) selects [web/app.ts](web/app.ts) as the worker. Edit that file for routes, forms and storage, or [web/assets.ts](web/assets.ts) for styles and browser behavior.

To build directly without running the test suite, use the project directory so the CLI reads both entry points.

```sh
npm ci --prefix examples/hono
go run . build -o bin/hono examples/hono
./bin/hono
```

[All examples](../) · [Hono integration guide](https://mygobind.syumai.dev/frameworks)
