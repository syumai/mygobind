---
title: Rails, Hono and Laravel
description: Bundle a web app, open a native window and test the rendered page.
---

These [desktop examples](https://github.com/syumai/mygobind/tree/main/examples) run framework code inside the executable. They need a system WebView. None starts a development server or requires a listening socket. The commands below use the [installed CLI](/examples) and Go 1.27.5 or newer. Run them in a desktop session. The builder downloads dependencies and stores executables in bin/.

See [Build and run examples](/examples) for a walkthrough of each app.

## Desktop features

The three apps use MyGo to set the window title from the current page, open the system print panel and ask for confirmation before deleting a record. Open a detail page to try **Print** and **Delete**. The desktop entry handles only known local action URLs. The page never receives unrestricted access to MyGo.

| Example | Try it | Session storage |
| --- | --- | --- |
| [Stockroom](https://github.com/syumai/mygobind/tree/main/examples/rails) | Edit a quantity and check the low-stock filter | Active Record and SQLite in the private Ruby filesystem |
| [Wayfinder](https://github.com/syumai/mygobind/tree/main/examples/laravel) | Plan a walk and filter by duration | Eloquent and SQLite in a private temporary directory |
| [Fieldnotes](https://github.com/syumai/mygobind/tree/main/examples/hono) | Write a note and search its contents | In-memory Hono worker |

**All three examples reset on quit.** The smoke tests create, read, update and delete sample records through the WebView. They check the native title and render a PDF in memory instead of opening the print panel. Test mode automatically accepts deletion for its own sample data. Run without `--smoke` for interactive dialogs.

## Hono on SpiderMonkey

**Fieldnotes** is a small notebook built with Hono. It renders a list, detail pages, a creation form and an editor. You can search notes, change a title and delete an entry. Notes live in memory for the current session. Quitting resets the notebook.

With Node 24 and npm installed, run the following from the repository root.

```sh
mygobind example build hono
./bin/hono
```

`mygobind example test hono` checks eight requests with Hono CLI and launches a hidden WebView. The desktop test follows links, submits forms, checks the search results and confirms deletion. It also checks that the stylesheet loaded and that typing in the editor updates the Hono Signals character count and preview.

### Bring your own Hono app

Use a JS or TS module with a default export implementing `fetch(request)`. The [example](https://github.com/syumai/mygobind/tree/main/examples/hono) uses a Hono instance. Install Hono with `npm install hono` and save the following files together.

**mygo.json**

```json
{
  "name": "Notebook",
  "mygobind": { "entry": "main.ts", "webEntry": "app.ts" }
}
```

**main.ts**

```ts
import mygo from "mygobind";

const win = mygo.newWindow({ title: "Notebook" });
mygo.pageLoadUrl(win, "app://localhost/");
```

**app.ts**

```ts
import { Hono } from "hono";

const app = new Hono();
app.get("/", c => c.html('<a href="/notes">Read notes</a>'));
app.get("/notes", c => c.html('<h1>Notes</h1><a href="/">Home</a>'));
export default app;
```

Launch the project with `mygobind run` from its directory. Use `mygobind build` to save `dist/Notebook`. The builder bundles the desktop entry and the worker module separately. The embedded SpiderMonkey worker handles requests for `app://localhost/` through MyGo's protocol handler. One worker processes requests serially and keeps module state across page loads. No Cloudflare account or deployment is required.

Use relative links and same-origin fetch paths. The worker sees an HTTP-style request URL internally. Serve CSS, images and browser scripts from routes. The bundler includes imported JavaScript dependencies and expects one ES module as output. The worker has Web APIs and no Node built-ins or desktop bridge. It inherits output settings only. See [runtime permissions](/permissions).

## Add a WebView client with Hono Signals

Keep the desktop code, routes and browser UI in one project. Use `npm install hono@5.0.6` for the version tested here. The Hono Signals API is experimental. Add `clientEntry` to the configuration above.

```json
{
  "mygobind": {
    "entry": "main.ts",
    "webEntry": "app.ts",
    "clientEntry": "client.tsx"
  }
}
```

In `app.ts`, replace the home route with HTML that loads the bundled assets.

```ts
app.get("/", c => c.html(`<!doctype html>
  <link rel="stylesheet" href="/client.css">
  <script defer src="/client.js"></script>
  <div id="app"></div>
  <a href="/notes">Read notes</a>`));
```

**client.tsx**

```tsx
/** @jsxImportSource hono/jsx */
import { render } from "hono/jsx/dom";
import { signal, computed } from "hono/jsx/signal";
import "./style.css";

function Counter() {
  const count = signal(0);
  const label = computed(() => `Count: ${count.value}`);
  return <button onClick={() => count.value++}>{label}</button>;
}

render(<Counter />, document.getElementById("app")!);
```

**style.css**

```css
button { margin: 1rem; padding: .6rem 1rem; font: inherit; }
```

Run `mygobind run` and click the counter. Its state lives in the current page. Use relative `fetch` requests to keep data in the worker across navigations. See the [Fieldnotes editor](https://github.com/syumai/mygobind/tree/main/examples/hono/client/index.tsx) for form submission and a live preview. The worker and browser can import the same pure modules. Each runs its own copy.

Both `run` and `build` bundle installed packages, local modules and imported CSS into the executable. Rerun the command after editing. The app protocol serves GET and HEAD requests for `/client.js` and, when CSS is bundled, `/client.css` before the worker. Other requests go to your worker. The Hono CLI alone only runs the worker. Use a project directory with mygobind to test the entire app.

For editor support, set `"jsx": "react-jsx"` and `"jsxImportSource": "hono/jsx"` in the TypeScript compiler options. The transform uses Hono. You can replace the TSX file with plain JS or TS and use the DOM directly. Keep MyGo calls in the desktop entry. See [permissions](/permissions).

### Client-only apps

Omit `webEntry` and keep `entry` and `clientEntry`. Open `app://localhost/` from `main.ts` as above. The CLI supplies an HTML page with a `<div id="app"></div>`, a stylesheet link and a deferred script. The same counter works without an HTTP server or worker. Add a worker when you need custom HTML, routes or an API.

## Rails and Laravel

Use a dedicated staging directory for the server application. For example, the following project loads a PHP entry and bundles the contents of `web/`.

```json
{
  "name": "Wayfinder",
  "mygobind": {
    "entry": "main.php",
    "webRoot": "web",
    "permissions": { "webTemp": true }
  }
}
```

Launch the assembled project with `mygobind run` or save an executable with `mygobind build`. The entry creates a window and calls `MyGo::pageLoadUrl($window, 'app://localhost/')`. For Rails, use a Ruby entry and `MyGo.page_load_url(window, "app://localhost/")`.

MyGo forwards requests for the app scheme to an in-process handler. The handler uses a separate guest with a private copy of the bundled files. Desktop script permissions do not grant that guest host files, environment variables or subprocess access. Treat all bundled code and pages as trusted. Keep external content out of this window. Review [runtime permissions](/permissions) and [distribution requirements](/distribution).

**Inspect the entire staging tree.** Every regular file outside .git can become part of the executable. Remove credentials, logs, caches containing user data and unnecessary dependencies. Packaging rejects symlinks, special files, .env files and master.key. The executable provides no secrecy. The builder merges each sample’s web directory and the shared CSS and JavaScript into the bundle.

### Rails

Install Git and Python 3. The builder downloads [go-ruby](https://github.com/syumai/go-ruby). The command fetches the [pinned Rails example](https://github.com/syumai/go-ruby-examples/tree/6b7625596c7312e829b29d6cbd07fa46ffad0b18/rails) and verifies its gem downloads. To reuse a prepared checkout, set `RAILS_ROOT` to its app directory. The tested layout contains `rails/config.ru`, `rails_gems/specifications`, `rails_support` and `vendor/<gem>/lib` under the web root. Rack uses one serialized session. A fresh Rails secret is generated on startup.

```sh
mygobind example build rails
./bin/rails
```

Stockroom uses Rails 8.1.4.1, ERB and Active Record. Its dashboard shows totals and low-stock counts. Add an item with a name, quantity and location. Change the quantity to two, select **Under 5 units**, then open the item to print its stock card. The server validates changes before saving them to SQLite.

The builder does not install gems. Applications requiring arbitrary native extensions, sockets or background workers need separate compatibility testing.

### Laravel

Install Git, Composer 2 and PHP 8.5 or 8.6 on the build machine. The command fetches [Tokyo on foot](https://github.com/syumai/go-php-examples/tree/f0ff7fab8a4aa1ce611e07ee23a845908c43cffe/laravel) and installs production dependencies from composer.lock. Set `LARAVEL_ROOT` to reuse an installed sample. Include the installed vendor directory, application files and public/index.php. The handler sends requests to the PHP front controller. Wayfinder adds an Eloquent model, input validation, a Blade interface and a SQLite database. Create a walk, enter its itinerary, then change its duration. The dashboard recalculates the total for the selected time range. Open a walk to print the itinerary.

```sh
mygobind example build laravel
./bin/laravel
```

PHP creates a fresh interpreter per request. The example explicitly enables [webTemp](/permissions) so the interpreters share one private writable copy of the web root. This keeps the SQLite database and compiled Blade views available across navigations. A normal shutdown removes the copy. Forced termination may leave files in the OS temporary directory.

Run `mygobind example test` for all three apps or name a subset with `mygobind example test rails laravel`. The generated binaries accept `--smoke` to repeat the hidden WebView check.
