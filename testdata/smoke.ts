import mygo from "mygobind";
if ((globalThis as typeof globalThis & {process: {env: Record<string, string>}}).process.env.MYGOBIND_SMOKE !== "yes") throw Error("missing environment permission");
const w: number = mygo.newWindow({Title: "TS", Hidden: true});
mygo.pageOnDidFinishLoad(w, () => {
    if (mygo.pageEval(w, "document.body.textContent") !== "Hello") throw Error("unexpected page");
    mygo.appQuit();
});
mygo.pageLoadHtml(w, "<body>Hello</body>");
