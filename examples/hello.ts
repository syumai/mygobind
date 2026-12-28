/// <reference path="../bindings/mygobind.d.ts" />
const options: mygobind.WindowOptions = {Title: "TypeScript", Width: 500, Height: 320};
const win: number = mygobind.newWindow(options);
mygobind.pageLoadHTML(win, "<h1>Hello from TypeScript</h1>", "");
