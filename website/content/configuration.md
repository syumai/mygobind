---
title: Project configuration
description: Keep your entry script, application name, output directory and permissions together.
---

Put **one** of `mygo.json` or `mygo.config.ts` in the project directory. The file names and shared fields follow [MyGo v0.11.1](https://github.com/egoist/mygo/blob/v0.11.1/docs/configuration.md). The `mygobind` object is an extension for this builder. MyGo's Go-package field `main` and mobile manifest permissions have separate meanings.

## JSON

Save this next to `hello.ts`. The optional [schema](https://mygobind.syumai.dev/mygobind.schema.json) supplies editor completions.

```json
{
  "$schema": "https://mygobind.syumai.dev/mygobind.schema.json",
  "name": "Hello",
  "version": "0.1.0",
  "out": "dist",
  "mygobind": {
    "entry": "hello.ts",
    "permissions": {
      "env": ["LANG"],
      "clipboard": ["write"],
      "shell": ["OpenExternal"]
    }
  }
}
```

Run `mygobind run` in that directory to launch the app. Use `mygobind build` to keep the executable. On macOS, the executable is `dist/Hello`. The repository includes a [minimal example project](https://github.com/syumai/mygobind/tree/main/examples/hello). Build it with `mygobind build examples/hello`.

| Field | Behavior |
| --- | --- |
| `name` | Application and executable name. Defaults to the directory name. |
| `version` | Sets App.Version before launch. Defaults to 0.1.0. |
| `out` | Project-relative output directory. Defaults to dist. Windows adds .exe. |
| `mygobind.entry` | Required project-relative script path. The extension selects the runtime. |
| `mygobind.webEntry` | Optional project-relative JS, JSX, TS or TSX worker module for a JS or TS desktop entry. |
| `mygobind.clientEntry` | Optional project-relative JS, JSX, TS or TSX WebView module for a JS or TS desktop entry. Supports CSS imports with or without a worker. |
| `mygobind.webRoot` | Optional project subdirectory to bundle for Rails or Laravel. |
| `mygobind.permissions` | Optional [runtime and native permissions](/permissions). Omit it for the defaults. |

The builder ignores unrelated top-level MyGo fields. It does not execute MyGo frontend build commands, build installers or sign apps. Unknown fields under `mygobind` fail the build.

## TypeScript

TypeScript configuration runs **on the build machine with your account's privileges**. Review it before running the builder. The app's runtime permissions do not constrain the build. Use JSON if you want a data-only configuration.

```ts
export default {
  name: "Notes",
  out: "build",
  mygobind: {
    entry: "notes.py",
    permissions: { clipboard: ["read", "write"] }
  }
};
```

The loader uses Bun when available, otherwise Node.js with TypeScript stripping support (Node 24 recommended). It accepts a default object, a promise, or a function receiving `{ command: "run" }` or `{ command: "build" }` according to the CLI command. If you import MyGo's defineConfig helper, install mygo-cli in the project. The extension fields are specific to mygobind.

## Bundled web applications

For JavaScript and TypeScript, use `mygobind.webEntry` to serve a [Hono application](/frameworks) inside the executable. For Ruby and PHP projects, set `mygobind.webRoot` to a dedicated project subdirectory. Review its contents before building. For PHP, `mygobind.permissions.webTemp` opts into a private writable copy shared by requests. See [Rails and Laravel](/frameworks).

## Command precedence

- `run` follows the same discovery and permission rules as `build`. It always uses a temporary output path. Only `build` accepts `-o`.
- `mygobind build` and `mygobind build ./project` look in exactly that directory. Two config files produce an error.
- `mygobind build --config ./project/local.json` selects a specific file. Its directory becomes the project root.
- `mygobind build -o ./preview ./project` overrides the output file, relative to the calling directory.
- `mygobind build script.py` builds only that script with defaults. It never implicitly runs an adjacent TypeScript config.
- Supplying `--allow` replaces both clipboard and shell grants with the exact MyGo methods listed on the command line. Other runtime permissions remain unchanged. Rebuild the executable to apply changes.
