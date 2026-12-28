import mygo from "mygobind";
const w: number = mygo.newWindow({Title: "TS", Hidden: true});
mygo.pageOnDidFinishLoad(w, () => {
    if (mygo.pageEval(w, "document.body.textContent") !== "Hello") throw Error("unexpected page");
    mygo.appQuit();
});
mygo.pageLoadHtml(w, "<body>Hello</body>");
