# Stockroom · Rails

Stockroom tracks inventory with Rails, ERB, Active Record and SQLite. The database lives in the embedded Ruby filesystem and resets on quit.

## Build and launch

You need Go 1.27.5 or newer, Git, Python 3, an internet connection and an active desktop session. The build fetches the gems, so you can skip installing Ruby and Bundler locally.

With the installed CLI, run `mygobind example run rails` from any directory. To build a reusable executable from this checkout, run these commands from the [repository root](../../).

```sh
go run . example build rails
./bin/rails
```

The command fetches the pinned [Rails starter](https://github.com/syumai/go-ruby-examples/tree/6b7625596c7312e829b29d6cbd07fa46ffad0b18/rails), verifies the gems and copies [web/](web/) over the staged Rails app. It adds [shared assets](../shared/) and builds the project with [mygo.json](mygo.json). Use this command for rebuilds because this checkout contains only the files that customize the starter.

## Try it

1. Choose **+ New item**. Enter a name, seven units and a shelf location. Select **Save item**.
2. Choose **Edit item**, reduce the quantity to two and save.
3. Return to **Inventory**, select **Under 5 units**, and open the item. Check the updated quantity and location.
4. Choose **Print stock card** for the native print panel or **Delete** for the confirmation dialog.

## Develop and test

Edit [main.rb](main.rb) for native actions, [the controller](web/app/controllers/products_controller.rb) for requests, [the model](web/app/models/product.rb) for validation or [the ERB view](web/app/views/products/screen.html.erb) for the interface.

Run `go run . example test rails` to rebuild and check the app in a hidden WebView. To test an existing binary, use `./bin/rails --smoke`. To reuse a prepared go-ruby-examples checkout, point RAILS_ROOT at its app directory containing `rails/`, `vendor/`, `rails_gems/` and `rails_support/`.

```sh
RAILS_ROOT=/path/to/go-ruby-examples/app go run . example build rails
```

[All examples](../) · [Framework guide](https://mygobind.syumai.dev/frameworks)
