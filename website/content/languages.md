---
title: Language examples
description: Use a short local name for the same desktop APIs in six languages.
---

The distribution name is **mygobind**. Each example opens a window and loads HTML. The optional base URL defaults to an empty string. No extra permissions are needed for these examples.

Run the commands from the repository root with `mygobind` on your PATH. To build the CLI locally or try all six scripts, see [Build and run examples](/examples).

## JavaScript and TypeScript

Both use the same ES module and [SpiderMonkey runtime](https://github.com/goccy/go-spidermonkey). The CLI resolves `mygobind` internally. Install the [package](https://github.com/syumai/mygobind/releases/tag/v0.1.0-experimental.6) for editor completions and TypeScript declarations in your own project.

```sh
npm install https://github.com/syumai/mygobind/releases/download/v0.1.0-experimental.6/mygobind-0.1.0-experimental.6.tgz
```

The module requires the desktop host. Browser APIs such as `document` live inside the WebView. The builder bundles local imports and installed npm packages from the entry directory. It resolves `mygobind` and supported `node:` built-ins through SpiderMonkey’s Node compatibility layer. See [runtime permissions](/permissions). Both the default import and [named imports](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/import) are supported. For example, `import { newWindow, pageLoadHtml } from "mygobind"` lets you call those functions directly.

### JavaScript

Use lower camel case, including acronyms such as Html and Url. The original spellings such as `pageLoadHTML` still work.

```javascript
import mygo from "mygobind";
const win = mygo.newWindow({title: "JavaScript", width: 500, height: 320});
mygo.pageLoadHtml(win, "<h1>Hello from SpiderMonkey</h1>");
```

```sh
mygobind build -o hello-js examples/hello/hello.js
./hello-js
```

### TypeScript

The package includes [module declarations](https://www.typescriptlang.org/docs/handbook/declaration-files/templates/module-d-ts.html). The CLI transpiles with esbuild. Check types separately. In the source checkout, run `npm ci --prefix website` followed by `website/node_modules/.bin/tsc -p tsconfig.json`.

```ts
import mygo from "mygobind";
const options: mygo.WindowOptions = {title: "TypeScript", width: 500, height: 320};
const win: number = mygo.newWindow(options);
mygo.pageLoadHtml(win, "<h1>Hello from TypeScript</h1>");
```

```sh
mygobind build -o hello-ts examples/hello/hello.ts
./hello-ts
```

## Python

[go-python](https://github.com/goccy/go-python) preloads the module. Use a local import alias and [PEP 8](https://peps.python.org/pep-0008/) snake_case functions. You can also write `from mygobind import new_window, page_load_html`.

```python
import mygobind as mygo

window = mygo.new_window({"title": "Python", "width": 500, "height": 320})
mygo.page_load_html(window, "<h1>Hello from Python</h1>")
```

```sh
mygobind build -o hello-py examples/hello/hello.py
./hello-py
```

## Perl

[go-perl](https://github.com/goccy/go-perl) preloads MyGoBind. Explicit imports keep the caller’s namespace small. You can also call `MyGoBind::new_window` directly. Follow [perlstyle](https://perldoc.perl.org/perlstyle) for function names and use `JSON::PP::true()` or `JSON::PP::false()` for booleans.

```perl
use strict;
use warnings;
use MyGoBind qw(new_window page_load_html);
my $win = new_window({title => "Perl", width => 500, height => 320});
page_load_html($win, "<h1>Hello from Perl</h1>");
```

```sh
mygobind build -o hello-pl examples/hello/hello.pl
./hello-pl
```

## PHP

[go-php](https://github.com/syumai/go-php) runs one PHP code block. Use a [class alias](https://www.php.net/manual/en/language.namespaces.importing.php) with [PSR-1](https://www.php-fig.org/psr/psr-1/) method casing. Supply options as associative arrays and pass method arguments positionally.

```php
<?php
use MyGoBind as MyGo;
$win = MyGo::newWindow(["title" => "PHP", "width" => 500, "height" => 320]);
MyGo::pageLoadHtml($win, "<h1>Hello from PHP</h1>");
```

```sh
mygobind build -o hello-php examples/hello/hello.php
./hello-php
```

## Ruby

Ruby scripts run on [go-ruby](https://github.com/syumai/go-ruby). The host preloads MyGoBind. Alias the module, use snake case and pass a block for events.

```ruby
MyGo = MyGoBind
window = MyGo.new_window(title: "Ruby", width: 500, height: 320)
MyGo.page_on_did_finish_load(window) do
  MyGo.window_set_title(window, "Ready")
end
MyGo.page_load_html(window, "<h1>Hello from Ruby</h1>")
```

```sh
mygobind build -o hello-ruby examples/hello/hello.rb
./hello-ruby
```

Call desktop methods from the entry script or its event blocks. The adapter uses a Fiber to exchange JSON messages with the Go host. See [frameworks](/frameworks) for Rails.
