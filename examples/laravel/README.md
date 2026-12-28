# Wayfinder · Laravel

Wayfinder plans walks with Laravel, Blade, Eloquent and SQLite. You can filter by walking time and print an itinerary. Changes last until you quit.

## Build and launch

You need Go 1.27.5 or newer, Git, Composer 2, PHP 8.5 or 8.6, an internet connection and an active desktop session. The finished app includes its PHP runtime.

With the installed CLI, run `mygobind example run laravel` from any directory. To build a reusable executable from this checkout, run these commands from the [repository root](../../).

```sh
go run . example build laravel
./bin/laravel
```

The command fetches the pinned [Laravel starter](https://github.com/syumai/go-php-examples/tree/f0ff7fab8a4aa1ce611e07ee23a845908c43cffe/laravel), installs production dependencies from composer.lock and adds [web/](web/) and the [shared assets](../shared/). Use this command for rebuilds because the front controller, bootstrap files and Composer packages come from the starter.

## Try it

1. Choose **+ New walk**, enter a name, 65 minutes and an itinerary. Select **Save walk**.
2. Choose **Edit walk**, shorten the walk to 30 minutes and save.
3. Return to **All walks**, select **Up to 40 min**, and check that the walk appears in the filtered list and totals.
4. Open the walk and choose **Print itinerary** for the native print panel or **Delete** for the confirmation dialog.

## Develop and test

Edit [main.php](main.php) for native actions, [routes](web/routes/web.php) and [the controller](web/app/Http/Controllers/WalkController.php) for requests, or [the Blade view](web/resources/views/planner.blade.php) for the interface.

[mygo.json](mygo.json) enables `permissions.webTemp` so separate PHP requests share the same SQLite file and Blade cache. Normal shutdown removes the private working directory. A crash can leave files in the OS temporary directory.

Run `go run . example test laravel` to rebuild and check the app in a hidden WebView. To test an existing binary, use `./bin/laravel --smoke`. To reuse a prepared checkout, point LARAVEL_ROOT at the starter directory containing `vendor/autoload.php`.

```sh
LARAVEL_ROOT=/path/to/go-php-examples/laravel go run . example build laravel
```

[All examples](../) · [Framework guide](https://mygobind.syumai.dev/frameworks)
