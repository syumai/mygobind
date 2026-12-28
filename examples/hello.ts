import mygo from "mygobind";
const options: mygo.WindowOptions = {title: "TypeScript", width: 500, height: 320};
const win: number = mygo.newWindow(options);
mygo.pageLoadHtml(win, "<h1>Hello from TypeScript</h1>");
