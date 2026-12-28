---
title: Language examples
description: The same window in four languages, with one interpreter per build.
---

The builder loads the generated library before the entry script. All five examples create a window and load HTML. The empty string is the base URL.

## Perl

[goccy/go-perl](https://github.com/goccy/go-perl) · Call MyGoBind:: functions directly. Use JSON::PP::true() and JSON::PP::false() for Boolean options.

```perl
use strict;
use warnings;
my $win = MyGoBind::new_window({Title => "Perl", Width => 500, Height => 320});
MyGoBind::page_load_html($win, "<h1>Hello from Perl</h1>", "");
```

```sh
mygobind build --allow NewWindow,Page.LoadHTML -o hello-pl examples/hello.pl
```

## JavaScript

[goccy/go-spidermonkey](https://github.com/goccy/go-spidermonkey) · The script runs in SpiderMonkey. Browser globals like document exist in the WebView only. This runtime does not provide Node.js APIs.

```javascript
const win = mygobind.newWindow({Title: "JavaScript", Width: 500, Height: 320});
mygobind.pageLoadHTML(win, "<h1>Hello from SpiderMonkey</h1>", "");
```

```sh
mygobind build --allow NewWindow,Page.LoadHTML -o hello-js examples/hello.js
```

## TypeScript

The generated [TypeScript declarations](https://github.com/syumai/mygobind/blob/main/bindings/mygobind.d.ts) describe the global API. The CLI strips types with esbuild and executes the result in SpiderMonkey. Use a self-contained script. Package imports are not bundled.

```ts
/// <reference path="../bindings/mygobind.d.ts" />
const options: mygobind.WindowOptions = {Title: "TypeScript", Width: 500, Height: 320};
const win: number = mygobind.newWindow(options);
mygobind.pageLoadHTML(win, "<h1>Hello from TypeScript</h1>", "");
```

```sh
npm ci --prefix website
website/node_modules/.bin/tsc --strict --noEmit examples/hello.ts
mygobind build --allow NewWindow,Page.LoadHTML -o hello-ts examples/hello.ts
```

## Python

[goccy/go-python](https://github.com/goccy/go-python) · The host preloads the mygobind module. Use Python dictionaries for option objects.

```python
import mygobind

window = mygobind.new_window({"Title": "Python", "Width": 500, "Height": 320})
mygobind.page_load_html(window, "<h1>Hello from Python</h1>", "")
```

```sh
mygobind build --allow NewWindow,Page.LoadHTML -o hello-py examples/hello.py
```

## PHP

[syumai/go-php](https://github.com/syumai/go-php) · Use a PHP script with a single code block. Pass associative arrays for options and positional arguments for calls.

```php
<?php
$win = MyGoBind::newWindow(["Title" => "PHP", "Width" => 500, "Height" => 320]);
MyGoBind::pageLoadHTML($win, "<h1>Hello from PHP</h1>", "");
```

```sh
mygobind build --allow NewWindow,Page.LoadHTML -o hello-php examples/hello.php
```
