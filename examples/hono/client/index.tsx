/** @jsxImportSource hono/jsx */
import { render } from "hono/jsx/dom";
import { batch, computed, signal } from "hono/jsx/signal";
import { bodyLimit } from "../limits";
import "./style.css";

const field = document.querySelector<HTMLTextAreaElement>("#editor textarea");
const tools = document.querySelector<HTMLElement>("#tools");
if (field && tools) {
  const draft = signal(field.value);
  const remaining = computed(() => bodyLimit - draft.value.length);
  field.addEventListener("input", () => batch(() => { draft.value = field.value; }));

  function DraftTools() {
    const preview = signal(false);
    return <>
      <div id="draft">
        <span id="remaining">{remaining} characters left</span>
        <button type="button" aria-expanded={preview.value}
          onClick={() => batch(() => { preview.value = !preview.value; })}>
          {preview.value ? "Hide preview" : "Show preview"}
        </button>
      </div>
      {preview.value && <div id="preview">{draft}</div>}
    </>;
  }
  render(<DraftTools />, tools);
}

document.addEventListener("submit", async event => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || !form.dataset.api) return;
  event.preventDefault();
  const button = form.querySelector<HTMLButtonElement>("button[type=submit],button:not([type])")!;
  button.disabled = true;
  try {
    const response = await fetch(form.dataset.api, {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(Object.fromEntries(new FormData(form)))
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error);
    location.replace(result.path);
  } catch (error) {
    form.querySelector("[role=alert]")!.textContent = String(error);
    button.disabled = false;
  }
});
document.body.dataset.ready = "true";
