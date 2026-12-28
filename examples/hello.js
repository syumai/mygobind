import mygo from "mygobind";
const win = mygo.newWindow({title: "JavaScript", width: 500, height: 320});
mygo.pageLoadHtml(win, "<h1>Hello from SpiderMonkey</h1>");
