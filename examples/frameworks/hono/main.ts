import mygo from "mygobind";
import app from "./app";

const test = mygo.args().includes("--smoke");
const win = mygo.newWindow({ title: "Hono", hidden: test });
if (test) mygo.pageOnDidFinishLoad(win, () => {
  const value = mygo.pageEval(win, `(() => { document.querySelector('button')?.click(); return document.body.textContent })()`);
  if (value !== "Hello, Hono!Done") throw Error(String(value));
  mygo.appQuit();
});
async function render() {
  const response = await app.request("/hello/Hono");
  if (!response.ok) throw Error(response.statusText);
  mygo.pageLoadHtml(win, await response.text());
}
render().catch(error => { setTimeout(() => { throw error; }, 0); });
