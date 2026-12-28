import mygo from "mygobind";
import { checkNotebook } from "./smoke";

const test = mygo.args().includes("--smoke");
const win = mygo.newWindow({ title: "Fieldnotes", width: 920, height: 780, hidden: test });
const check = test ? checkNotebook(win) : undefined;

mygo.pageOnDidFinishLoad(win, () => {
  const url = mygo.pageUrl(win);
  if (!url.startsWith("app://localhost/")) return;
  mygo.windowSetTitle(win, String(mygo.pageEval(win, "document.title")));
  const action = /^app:\/\/localhost\/notes\/\d+\?native=(print|delete)$/.exec(url)?.[1];
  if (action === "print") {
    if (test) {
      if (!mygo.pagePrintToPdf(win, {}).startsWith("JVBER")) throw Error("Invalid PDF");
    } else {
      mygo.pagePrint(win);
    }
  } else if (action === "delete") {
    const confirmed = test || mygo.dialogMessage({
      title: "Fieldnotes", message: "Delete this note?", buttons: ["Cancel", "Delete"],
      cancelButton: 0, defaultButton: 0, destructiveButtons: [1],
    }).Button === 1;
    mygo.pageEval(win, confirmed
      ? "document.querySelector('#delete').requestSubmit()"
      : "location.replace(location.pathname)");
    return;
  }
  check?.();
});
mygo.pageLoadUrl(win, "app://localhost/");
