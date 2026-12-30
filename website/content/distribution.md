---
title: Runtime licenses
description: Prepare notices and source materials before distributing an executable.
---

**Experimental.** The [MIT license for mygobind](https://github.com/syumai/mygobind/blob/main/LICENSE) covers the project's own code. A compiled application contains MyGo, Go dependencies and a translated interpreter. Their licenses still apply. Publishing a script and distributing a compiled app involve different materials.

## Prepare a release

1. Inspect the actual executable with `go version -m ./hello`. Record the compiler, module versions, patches and build settings.
2. Export the notices for the selected target. Include them in the distribution, along with the notices for your own code, assets and additional dependencies.
3. Check the source and relinking requirements below. Test that recipients can access the materials for the exact version shipped.

```sh
mygobind notices ts > THIRD-PARTY-NOTICES.txt
```

Targets are `pl`, `js`, `ts`, `py`, `php`, `rb` and `cli`. Use `cli` for the builder itself. It includes esbuild. The [notice files](https://github.com/syumai/mygobind/tree/main/notices) collect the pinned modules' license texts and notices. They can include extra notices for other platforms. The command does not collect source archives, object files or your custom dependencies.

## Ruby and bundled frameworks

Run `mygobind notices rb`. The notice generator reads ruby.DistributionFiles(), including the reactor hash. Include the notices from the [pinned go-ruby release](https://github.com/syumai/go-ruby/tree/v0.1.0) with its LICENSE, LICENSE.wasmify, LICENSE.wasm2go, DISTRIBUTION.md and licenses directory. The [Ruby license](https://www.ruby-lang.org/en/about/license.txt) offers a two-clause BSD option. Preserve the copyright, conditions and disclaimer. Check LEGAL and REACTOR.md for separately licensed components and static extensions.

Review Rails and every bundled gem, Laravel and Composer packages, Hono and bundled npm dependencies individually. The builder does not collect their notices. Check the final module list when upgrading the runtime.

## PHP

Run `mygobind notices php` to export the [go-php wrapper license and distribution guide](https://github.com/syumai/go-php/tree/v0.1.0) and the [phpwasm2go runtime notices](https://github.com/syumai/phpwasm2go/tree/v0.3.1), including the reactor digest. The wrapper's original code is MIT licensed. Preserve the separate PHP, Zend and component notices, including the FreeType credit.

**Review the [PHP distribution guide](https://github.com/syumai/go-php/blob/v0.1.0/DISTRIBUTION.md) before shipping.** The translated runtime includes components even if your script never calls them.

- **GNU MP 6.3.0** uses LGPL 3.0 or later in this build. Include the GPL and LGPL texts. Review [LGPLv3 section 4](https://www.gnu.org/licenses/lgpl-3.0.html#section4) for the source, application code and installation information needed to rebuild with a modified library.
- **GNU libiconv 1.19** uses LGPL 2.1 or later. Check the individual terms for **libmbfl and libbcmath** as well. Some files refer to the [Library GPL version 2](https://www.gnu.org/licenses/old-licenses/lgpl-2.0.html). Review [LGPL 2.1 section 6](https://www.gnu.org/licenses/old-licenses/lgpl-2.1.html#section6). Preserve notices and license texts, and review downstream restrictions on modification and reverse engineering for debugging.

For the section 6(a) route, provide the corresponding library source including changes, the application object code or source needed to relink with a modified library, and the necessary build scripts and data. Preserve the translation steps from PHP sources through WASI and generated Go. Test the rebuild. A link to a repository or a text notice alone does not provide that kit. Evaluate other section 6 options with counsel where appropriate.

## JavaScript and TypeScript

Both use SpiderMonkey. The Go adapter is MIT licensed. The [translated engine source](https://github.com/goccy/spidermonkeywasm2go/tree/v0.3.0) is covered by [MPL 2.0 sections 3.1–3.4](https://www.mozilla.org/en-US/MPL/2.0/). Make the covered source, including your changes to covered files, available under MPL 2.0. Tell recipients how to obtain it. The generated notice includes a source location for the unmodified pinned engine. Verify availability and update it if you change the engine. Separate application files can retain their own license.

## Perl

The adapter is MIT licensed. The [translated Perl interpreter](https://github.com/goccy/perlwasm2go/tree/v0.3.2) and embedded Perl library are offered under the Artistic License or GPL version 1 or later. Choose and follow one route. The [Artistic License](https://dev.perl.org/licenses/artistic.html) has specific conditions for modified distributions, executable forms and embedded commercial use. Reassess those conditions if you expose an interpreter to users. The GPL route has its own source and licensing requirements.

## Python

Keep the copyright notices and [CPython license](https://docs.python.org/3/license.html) for the [translated interpreter](https://github.com/goccy/pythonwasm2go/tree/v0.4.0) and repackaged standard library. Include a brief summary of changes for a distributed derivative under the PSF agreement. Review bundled modules' individual terms as well.

This checklist is engineering guidance for the pinned versions. Obtain legal advice for your actual release, especially if distributing a closed-source PHP application.
