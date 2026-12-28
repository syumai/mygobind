---
title: Values and events
description: Work with window IDs, option objects, callbacks and errors.
---

## Window and page IDs

`newWindow` returns an integer. Pass it first to both window and page functions. Each window has its own page. A closed window's ID is invalid. The ID is also what you get from `focusedWindow`, which can return null when no window has focus.

## Wait for a page

A native call can trigger a new event. The host queues callbacks and runs them one at a time after the current script or callback returns. Register the handler before loading the page. Avoid blocking loops in the script.

Build this example with `--allow NewWindow,Page.LoadHTML,Page.OnDidFinishLoad,Page.Eval,Window.SetTitle`.

```js
import mygo from "mygobind";

const win = mygo.newWindow({Title: "Loading", Width: 580, Height: 360});
const subscription = mygo.pageOnDidFinishLoad(win, () => {
  const heading = mygo.pageEval(win, "document.querySelector('h1').textContent");
  mygo.windowSetTitle(win, heading);
  mygo.off(subscription);
});
mygo.pageLoadHtml(win, "<h1>Ready</h1>", "");
```

Only zero-argument notifications are supported. Each registration returns an integer. Pass it to `off` when you no longer need the callback. Registering a handler for the last window closing takes over the normal quit behavior. Call `appQuit()` explicitly in that case, or in a tool that never opens a window.

## Calling conventions

- Option keys are case-insensitive. For example, `title`, `width` and `hidden` match MyGo fields `Title`, `Width` and `Hidden`. Omit unused fields. Use [WindowOptions](https://pkg.go.dev/github.com/egoist/mygo@v0.11.1#WindowOptions) for field descriptions. Only JSON-compatible fields work. Omit native pointers such as `Parent`, function fields and service objects.
- Arguments cross the bridge as JSON. Byte slices use Base64. JavaScript numbers have limited precision for large integers.
- A single return value is unwrapped. Multiple values, such as width and height from `windowSize`, become an array. A Go error raises a guest exception. Uncaught errors terminate the app with a nonzero status.
- `args()` gives the executable's command-line arguments, excluding its name.

## Native dialog

Build this example with `--allow Dialog.Message,Clipboard.WriteText`.

```python
import mygobind as mygo

result = mygo.dialog_message({
    "Title": "Clipboard",
    "Message": "Copy a greeting?",
    "Buttons": ["Copy", "Cancel"],
})
if result["Button"] == 0:
    mygo.clipboard_write_text("Hello from Python")
mygo.app_quit()
```
