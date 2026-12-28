import { Hono, type Context } from "hono";
import { html } from "hono/html";
import { client, styles } from "./assets";

type Note = { id: number; title: string; body: string };
const notes = new Map<number, Note>();
let nextId = 1;
function add(title: string, body: string) {
  const note = { id: nextId++, title, body };
  notes.set(note.id, note);
  return note;
}
add("Along the Kanda River", "Walk east from Ochanomizu before the morning rush. The green bridge makes a good spot to sketch the three train lines.");
add("The book district", "Start at Jimbocho station. Look for the shelves of old maps outside the small shops on Yasukuni Street.");
add("Blue hour in Yanaka", "Bring the 35 mm lens. Follow the narrow lanes to the steps above the market and look west.");

const app = new Hono();
app.use("*", async (c, next) => {
  await next();
  c.header("Cache-Control", "no-store");
});
app.get("/style.css", c => c.body(styles, 200, { "Content-Type": "text/css" }));
app.get("/client.js", c => c.body(client, 200, { "Content-Type": "text/javascript" }));

function page(title: string, content: ReturnType<typeof html>) {
  return html`<!doctype html>
    <html lang="en"><head><meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>${title} · Fieldnotes</title>
    <link rel="stylesheet" href="/style.css"><script defer src="/client.js"></script></head>
    <body><header><a class="brand" href="/">Fieldnotes</a>
    <a href="/new" class="primary">+ New note</a></header>
    <main>${content}</main><footer>Session notebook · Notes reset when you quit.</footer></body></html>`;
}

app.get("/", c => {
  const query = (c.req.query("q") ?? "").trim();
  const matches = [...notes.values()].reverse().filter(n =>
    (n.title + " " + n.body).toLowerCase().includes(query.toLowerCase()));
  return c.html(page("Notebook", html`
    <h1>Notebook</h1>
    <form role="search"><input name="q" type="search" value="${query}" aria-label="Search notes"
      placeholder="Search notes"><button>Search</button></form>
    <p class="summary">${matches.length} ${matches.length === 1 ? "note" : "notes"}
      ${query ? html` · <a href="/">Clear search</a>` : ""}</p>
    ${matches.map(n => html`<a class="note" href="/notes/${n.id}">
      <span>No. ${n.id}</span><div><strong>${n.title}</strong><p>${n.body}</p></div><b>↗</b></a>`)}
    ${matches.length ? "" : html`<p>No notes found. <a href="/new">Write a note</a></p>`}`));
});

function editor(note?: Note) {
  const title = note ? "Edit note" : "New note";
  return page(title, html`<a href="/">← Notebook</a><h1>${title}</h1>
    <form id="editor" data-api="/api/notes${note ? "/" + note.id : ""}" method="post">
      <label>Title<input name="title" required maxlength="100" value="${note?.title ?? ""}"></label>
      <label>Notes<textarea name="body" rows="8" maxlength="4000">${note?.body ?? ""}</textarea></label>
      <button class="primary">Save note</button>
      <a href="${note ? "/notes/" + note.id : "/"}">Cancel</a>
      <p role="alert"></p>
    </form>`);
}
app.get("/new", c => c.html(editor()));
app.get("/notes/:id/edit", c => {
  const note = notes.get(Number(c.req.param("id")));
  return note ? c.html(editor(note)) : c.notFound();
});
app.get("/notes/:id", c => {
  const note = notes.get(Number(c.req.param("id")));
  if (!note) return c.notFound();
  return c.html(page(note.title, html`<a href="/">← Notebook</a>
    <article><h1>${note.title}</h1><p>${note.body}</p></article>
    <a class="primary" href="/notes/${note.id}/edit">Edit note</a>
    <a id="print" href="?native=print">Print note</a>
    <a id="remove" href="?native=delete">Delete note</a>
    <form id="delete" method="post" data-api="/api/notes/${note.id}/delete">
      <button>Confirm deletion</button><p role="alert"></p>
    </form>`));
});
app.notFound(c => c.html(page("Not found", html`<h1>Note not found</h1><a href="/">← Notebook</a>`), 404));

async function save(c: Context, id?: number) {
  if (id !== undefined && !notes.has(id)) return c.json({ error: "Note not found" }, 404);
  const data = await c.req.json<{title?: unknown; body?: unknown}>().catch(() => null);
  const title = typeof data?.title === "string" ? data.title.trim() : "";
  if (!title || title.length > 100 || typeof data?.body !== "string" || data.body.length > 4000) {
    return c.json({ error: "Enter a title of 1–100 characters and up to 4,000 characters of notes." }, 400);
  }
  const note = id === undefined ? add(title, data.body) : { id, title, body: data.body };
  notes.set(note.id, note);
  return c.json({ path: "/notes/" + note.id }, id === undefined ? 201 : 200);
}
app.post("/api/notes", c => save(c));
app.post("/api/notes/:id", c => save(c, Number(c.req.param("id"))));
app.post("/api/notes/:id/delete", c => {
  if (!notes.delete(Number(c.req.param("id")))) return c.json({ error: "Note not found" }, 404);
  return c.json({ path: "/" });
});
export default app;
