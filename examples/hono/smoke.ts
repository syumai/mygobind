import mygo from "mygobind";

export function checkNotebook(win: number) {
  const steps = [
    ["/", "Notebook", "document.querySelector('a[href=\"/new\"]').click()"],
    ["/new", "New note", `document.querySelector('[name=title]').value='Museum <visit>';
      document.querySelector('textarea').value='日本語 & sketches';
      document.querySelector('#editor button').click()`],
    ["/notes/4", "Museum <visit>", `if (document.querySelector('article p').textContent !== '日本語 & sketches') return 'body mismatch';
      document.querySelector('a[href$="/edit"]').click()`],
    ["/notes/4/edit", "Edit note", `document.querySelector('[name=title]').value='Sketchbook';
      document.querySelector('#editor button').click()`],
    ["/notes/4", "Sketchbook", "document.querySelector('.brand').click()"],
    ["/", "Notebook", `document.querySelector('[name=q]').value='sketchbook';
      document.querySelector('button').click()`],
    ["/?q=sketchbook", "Notebook", `if (document.querySelectorAll('.note').length !== 1) return 'filter mismatch';
      document.querySelector('.note').click()`],
    ["/notes/4", "Sketchbook", "document.querySelector('#print').click()"],
    ["/notes/4?native=print", "Sketchbook", "document.querySelector('#remove').click()"],
    ["/", "Notebook", `if (document.querySelectorAll('.note').length !== 3 || document.querySelector('a[href="/notes/4"]')) return 'delete failed'`],
  ];
  return () => {
    const [path, title, action] = steps.shift()!;
    if (mygo.windowTitle(win) !== title + " · Fieldnotes") throw Error("Unexpected window title");
    const result = mygo.pageEval(win, `(() => {
      if (location.pathname + location.search !== ${JSON.stringify(path)}
          || document.querySelector('h1')?.textContent !== ${JSON.stringify(title)}
          || !document.body.dataset.ready || getComputedStyle(document.body).getPropertyValue("--paper").trim() !== "#f8f6ef") {
        return location.href + ' ' + document.body.innerText;
      }
      ${action};
      return 'ok';
    })()`);
    if (result !== "ok") throw Error(`Expected ${path} (${title}), got ${String(result)}`);
    if (!steps.length) mygo.appQuit();
  };
}
