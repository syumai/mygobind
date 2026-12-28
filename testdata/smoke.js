const w = mygobind.newWindow({Title: "JS", Hidden: true});
mygobind.pageOnDidFinishLoad(w, () => {
    if (mygobind.pageEval(w, "document.body.textContent") !== "Hello") throw Error("unexpected page");
    mygobind.appQuit();
});
mygobind.pageLoadHTML(w, "<body>Hello</body>", "");
