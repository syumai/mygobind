# Stockroom · Rails

Stockroom tracks inventory with Rails, ERB, Active Record and SQLite. The database lives in the embedded Ruby filesystem and resets on quit.

## Build and launch

From the [repository root](../../), use Go 1.27.5 or newer, Git, Python 3, an internet connection and an active desktop session. The build fetches the gems, so you can skip installing Ruby and Bundler locally.

```sh
./scripts/frameworks.sh rails
./bin/rails
```

The script fetches the pinned [Rails starter](https://github.com/syumai/go-ruby-examples/tree/6b7625596c7312e829b29d6cbd07fa46ffad0b18/rails), verifies the gems and copies [web/](web/) over the staged Rails app. It adds [shared assets](../shared/) and builds the project with [mygo.json](mygo.json). Use the script for rebuilds because this checkout contains only the files that customize the starter.

## Try it

1. Choose **+ New item**. Enter a name, seven units and a shelf location. Select **Save item**.
2. Choose **Edit item**, reduce the quantity to two and save.
3. Return to **Inventory**, select **Under 5 units**, and open the item. Check the updated quantity and location.
4. Choose **Print stock card** for the native print panel or **Delete** for the confirmation dialog.

## Develop and test

Edit [main.rb](main.rb) for native actions, [the controller](web/app/controllers/products_controller.rb) for requests, [the model](web/app/models/product.rb) for validation or [the ERB view](web/app/views/products/screen.html.erb) for the interface.

The build runs a hidden WebView test. Repeat it with `./bin/rails --smoke`. To reuse a prepared go-ruby-examples checkout, point RAILS_ROOT at its app directory containing `rails/`, `vendor/`, `rails_gems/` and `rails_support/`.

```sh
RAILS_ROOT=/path/to/go-ruby-examples/app ./scripts/frameworks.sh rails
```

[All examples](../) · [Framework guide](https://mygobind.syumai.dev/frameworks)
