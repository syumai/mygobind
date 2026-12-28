# mygobind for JavaScript and TypeScript

**Experimental** · [Desktop host](https://github.com/syumai/mygobind) · [API reference](https://mygobind.syumai.dev/api)

This ESM package provides the host's JavaScript exports and TypeScript declarations. Use the mygobind CLI to build a desktop app. The CLI supplies this module at build time. Install it in your project for editor completion and type checking. Running an app requires the embedded MyGo host.

```ts
import mygo from "mygobind";

const win = mygo.newWindow({ title: "Hello", width: 500, height: 320 });
mygo.pageLoadHtml(win, "<h1>Hello from TypeScript</h1>");
```

Named imports such as `import { newWindow } from "mygobind"` work too.

```sh
go install github.com/syumai/mygobind@latest
mygobind build --allow NewWindow,Page.LoadHTML -o hello hello.ts
```

MIT for the package. Read [permissions](https://mygobind.syumai.dev/permissions) and [runtime license obligations](https://mygobind.syumai.dev/distribution) before distributing an executable.
