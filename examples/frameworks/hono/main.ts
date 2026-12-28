import mygo from "mygobind";
import { checkNotebook } from "./smoke";

const test = mygo.args().includes("--smoke");
const win = mygo.newWindow({ title: "Fieldnotes", width: 920, height: 780, hidden: test });
if (test) checkNotebook(win);
mygo.pageLoadUrl(win, "app://localhost/");
