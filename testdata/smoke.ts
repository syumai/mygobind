/// <reference path="../bindings/mygobind.d.ts" />
const w: number = mygobind.newWindow({Title: "TS", Hidden: true});
mygobind.pageOnDidFinishLoad(w, () => {
    if (mygobind.pageEval(w, "document.body.textContent") !== "Hello") throw Error("unexpected page");
    mygobind.appQuit();
});
mygobind.pageLoadHTML(w, "<body>Hello</body>", "");
