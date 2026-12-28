#!/bin/sh
# Refresh notices from modules pinned in go.mod. Review changes before release.
set -eu
cd "$(dirname "$0")/.."
go mod download
mkdir -p notices
copy() {
  module=$1
  shift
  location=$(go list -m -f '{{.Dir}}' "$module")
  version=$(go list -m -f '{{.Version}}' "$module")
  for file do
    printf '\n==== %s %s / %s ====\n\n' "$module" "$version" "$file"
    cat "$location/$file"
    printf '\n'
  done
}
root=$(go env GOROOT)
if [ ! -f "$root/LICENSE" ]; then root="$root/.."; fi
{
 printf 'Go standard library\n\n'
 cat "$root/LICENSE"
 copy github.com/egoist/mygo LICENSE internal/shader/LICENSE
 copy github.com/ebitengine/purego LICENSE
 copy golang.org/x/net LICENSE
 copy golang.org/x/text LICENSE
 copy golang.org/x/sys LICENSE
} > notices/common.txt
copy github.com/evanw/esbuild LICENSE.md > notices/cli.txt
{
 printf 'Perl 5 and its translated interpreter are available under the Artistic License or GPL version 1 or later.\n'
 copy github.com/goccy/go-perl LICENSE LICENSE-ARTISTIC LICENSE-GPL
 copy github.com/goccy/perlwasm2go LICENSE LICENSE-ARTISTIC LICENSE-GPL
} > notices/pl.txt
{
 copy github.com/goccy/go-python LICENSE LICENSE-PSF
 copy github.com/goccy/pythonwasm2go LICENSE
} > notices/py.txt
{
 printf 'SpiderMonkey is copyright the Mozilla project and its contributors.\nThe translated engine is distributed under MPL 2.0. Source for this version is available at\nhttps://github.com/goccy/spidermonkeywasm2go/tree/%s\n' "$(go list -m -f '{{.Version}}' github.com/goccy/spidermonkeywasm2go)"
 copy github.com/goccy/go-spidermonkey LICENSE
 copy github.com/andybalholm/brotli LICENSE
 copy golang.org/x/crypto LICENSE
 copy github.com/goccy/spidermonkeywasm2go LICENSE
} > notices/js.txt
{
 cat <<'PHP'
This product includes PHP software, freely available from https://www.php.net/.
This product uses libmbfl and libbcmath. Both libraries and their use are
covered by the GNU Lesser General Public License, version 2.1.
Portions of this software are copyright © 2026 The FreeType Project
(https://freetype.org). All rights reserved. This software is based in
part on the work of the FreeType Team.
PHP
 dir=$(go list -m -f '{{.Dir}}' github.com/syumai/go-php)
 for path in "$dir"/NOTICE* "$dir"/LICENSE*; do
   copy github.com/syumai/go-php "${path##*/}"
 done
} > notices/php.txt
vm=github.com/syumai/go-ruby/internal/internal/wasm2go
go run -trimpath "-gcflags=$vm/...=-N -l" "-gcflags=$vm/p13=-l" \
  scripts/ruby-notices.go "$(go list -m -f '{{.Version}}' github.com/syumai/go-ruby)" > notices/rb.txt
