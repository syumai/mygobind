---
title: Permissions
description: Select exactly which native APIs a script can call.
---

Every language uses the same host-side permission check. Only `App.Quit` and `Off` (unsubscribe) work by default. The CLI embeds an allowlist in the executable. Rebuild it to change the policy.

## Grant methods at build time

```sh
mygobind methods
mygobind build --allow NewWindow,Page.LoadHTML -o hello examples/hello.ts
```

Use case-sensitive names from the [API reference](/api). Repeat `--allow` or separate names with commas. Unknown names and wildcards fail the build. Generated functions still exist when denied. The host rejects the request before decoding method arguments, even if a script calls the underlying bridge directly. An uncaught permission error exits the app with a failure status.

| Operation | Example grant | Scope |
| --- | --- | --- |
| Read text | `Clipboard.ReadText` | Clipboard contents may contain private data |
| Write text | `Clipboard.WriteText` | Replaces clipboard contents |
| Select files | `Dialog.Open` | Returns paths chosen in a native dialog |
| Read arguments | `Args` | All arguments passed to the built executable |
| Open links | `Shell.OpenExternal` | Can launch other applications |
| Render HTML | `Page.LoadHTML` | Allows page scripts and resource requests |
| Run page JavaScript | `Page.Eval` | Access to the document and its browser context |

## Boundaries

Granting a method allows **all of its arguments**. For example, `NewWindow` can take a URL and page options. Denying `Page.LoadURL` alone cannot prevent navigation. A grant applies to every window the script can address. Check combinations of grants before distribution.

The interpreter adapters use the default runtime configurations. They do not mount the host filesystem, pass through the host environment or install process execution and network hooks. The MyGo allowlist does not change interpreter configuration. Standard output and diagnostics from Perl, Python and PHP are forwarded to the app's output streams.

Use trusted scripts and page content. This experimental check controls MyGo calls. WebView networking, browser permissions, operating system actions, runtime vulnerabilities and resource exhaustion remain outside its scope. Use separate OS controls if isolation is required.
