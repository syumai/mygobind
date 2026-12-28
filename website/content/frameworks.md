---
title: Rails, Hono and Laravel
description: Bundle a web app, open a native window and test the rendered page.
---

These [desktop examples](https://github.com/syumai/mygobind/tree/main/examples/frameworks) run framework code inside the executable. They need a system WebView. None starts a development server or requires a listening socket. Run the tests from the repository root with Go 1.27.5 or newer, Git, Python 3 and an active desktop session. The script downloads build dependencies and stores executables in bin/.

## Hono on SpiderMonkey

From the repository root, run the following commands with Node 24, npm and Go installed.

```sh
scripts/frameworks.sh hono
bin/hono
```

The script installs locked dependencies, lists routes with Hono CLI, checks a request and builds the TypeScript entry. The entry calls `app.request("/hello/Hono")` inside SpiderMonkey, reads the response and loads it into the window with `pageLoadHtml`. The smoke test clicks a button and checks the heading and updated button text.

This example renders a single response. To change routes, request and load the next response explicitly. The WebView has its own JavaScript environment. Browser navigation and fetch calls do not automatically reach the Hono instance.

## Rails and Laravel

Use a dedicated staging directory for the server application. For example, the following project loads a PHP entry and bundles the contents of `web/`.

```json
{
  "name": "Laravel",
  "mygobind": { "entry": "main.php", "webRoot": "web" }
}
```

Run `mygobind build` from this project. The entry creates a window and calls `MyGo::pageLoadUrl($window, 'app://localhost/')`. For Rails, use a Ruby entry and `MyGo.page_load_url(window, "app://localhost/hello/Rails")`.

MyGo forwards requests for the app scheme to an in-process handler. The handler uses a separate guest with a private copy of the bundled files. Desktop script permissions do not grant that guest host files, environment variables or subprocess access. Treat all bundled code and pages as trusted. Keep external content out of this window. Review [runtime permissions](/permissions) and [distribution requirements](/distribution).

**Inspect the entire staging tree.** Every regular file outside .git can become part of the executable. Remove credentials, logs, caches containing user data and unnecessary dependencies. Packaging rejects symlinks, special files, .env files and master.key. The executable provides no secrecy. Changes to guest files disappear when the guest closes.

### Rails

The builder downloads [go-ruby](https://github.com/syumai/go-ruby). The test script fetches the [pinned Rails example](https://github.com/syumai/go-ruby-examples/tree/6b7625596c7312e829b29d6cbd07fa46ffad0b18/rails) and verifies its gem downloads. To reuse a prepared checkout, set `RAILS_ROOT` to its app directory. The tested layout contains `rails/config.ru`, `rails_gems/specifications`, `rails_support` and `vendor/<gem>/lib` under the web root. Rack uses one serialized session. A fresh Rails secret is generated on startup.

```sh
scripts/frameworks.sh rails
bin/rails
```

The sample uses Rails 8.1.4.1 and ERB. The test checks the rendered heading, navigates from /hello/Rails to /hello/Ruby and checks the updated heading. The builder does not install gems. Applications requiring arbitrary native extensions, sockets or background workers need separate compatibility testing.

### Laravel

Install Composer 2 and PHP 8.6 on the build machine. The test script fetches [Tokyo on foot](https://github.com/syumai/go-php-examples/tree/f0ff7fab8a4aa1ce611e07ee23a845908c43cffe/laravel) and installs production dependencies from composer.lock. Set `LARAVEL_ROOT` to reuse an installed sample. Include the installed vendor directory, application files and public/index.php. The handler sends requests to the PHP front controller. This example uses inline styles and stateless routes.

```sh
scripts/frameworks.sh laravel
bin/laravel
```

The test reads the Blade heading, clicks the 40-minute filter and checks the selected link after navigation. Test custom static assets, persistence, forms and session middleware separately.

The test script accepts multiple targets, for example `scripts/frameworks.sh rails hono laravel`. The generated binaries accept `--smoke` to repeat the hidden WebView check.
