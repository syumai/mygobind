import { newWindow, pageOnDidFinishLoad, pageEval, appQuit, pageLoadHtml } from "mygobind";
const w = newWindow({Title: "JS", Hidden: true});
pageOnDidFinishLoad(w, () => {
    if (pageEval(w, "document.body.textContent") !== "Hello") throw Error("unexpected page");
    appQuit();
});
pageLoadHtml(w, "<body>Hello</body>");
