#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p bin
go build -o bin/mygobind .
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fetch_example() {
  git init -q "$work/$1"
  git -C "$work/$1" fetch -q --depth 1 "https://github.com/syumai/$1.git" "$2"
  git -C "$work/$1" checkout -q --detach FETCH_HEAD
}
if [ "$#" -eq 0 ]; then set -- hono; fi
for app do
  sample=examples/$app
  dir=$work/$app
  case "$app" in
    hono)
      (cd "$sample" && npm ci && npx hono routes web/app.ts && npx hono batch requests.jsonl web/app.ts --compact)
      dir=$sample ;;
    rails|laravel)
      mkdir -p "$dir/web"
      cp "$sample"/main.* "$sample/mygo.json" "$dir/"
      if [ "$app" = rails ]; then
        if [ -z "${RAILS_ROOT:-}" ]; then
          fetch_example go-ruby-examples 6b7625596c7312e829b29d6cbd07fa46ffad0b18
          (cd "$work/go-ruby-examples" && python3 fetch.py && cp -R rails app/)
        fi
        base=${RAILS_ROOT:-$work/go-ruby-examples/app}
        for name in rails rails_gems rails_support vendor; do cp -R "$base/$name" "$dir/web/"; done
        cp -R "$sample/web/." "$dir/web/rails/"
      else
        if [ -z "${LARAVEL_ROOT:-}" ]; then
          fetch_example go-php-examples f0ff7fab8a4aa1ce611e07ee23a845908c43cffe
          (cd "$work/go-php-examples/laravel" && composer install --no-dev --no-plugins --no-scripts --prefer-dist --no-interaction)
        fi
        base=${LARAVEL_ROOT:-$work/go-php-examples/laravel}
        for name in app bootstrap public resources routes vendor composer.json; do cp -R "$base/$name" "$dir/web/"; done
        if [ -d "$base/config" ]; then cp -R "$base/config" "$dir/web/"; fi
        find "$dir/web/vendor" -type f -name ".env.*" -delete
        mkdir -p "$dir/web/storage/framework/views"
        touch "$dir/web/storage/framework/views/.keep"
        cp -R "$sample/web/." "$dir/web/"
      fi
      cp -R examples/shared "$dir/web/" ;;
    *) exit 2 ;;
  esac
  bin/mygobind build -o "bin/$app" "$dir"
  mkdir -p "$work/temp"
  TMPDIR="$work/temp" python3 -c 'import subprocess,sys; subprocess.run([sys.argv[1], "--smoke"], check=True, timeout=240)' "$PWD/bin/$app"
  if find "$work/temp" -name 'mygobind-php-*' | grep -q .; then
    echo "Temporary PHP application was not removed" >&2
    exit 1
  fi
  echo "$app WebView passed"
done
