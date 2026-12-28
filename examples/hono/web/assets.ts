// These routes exercise real WebView subresource requests.
export const client = `
document.addEventListener("submit", async event => {
  const form = event.target;
  if (!form.dataset.api) return;
  event.preventDefault();
  const button = form.querySelector("button");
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
    form.querySelector("[role=alert]").textContent = error.message;
    button.disabled = false;
  }
});
document.body.dataset.ready = "true";
`;

export const styles = `
*{box-sizing:border-box}
body{--ink:#233e36;--paper:#f8f6ef;--rule:#d9dbcc;margin:0 auto;padding:0 6%;max-width:900px;background:var(--paper);color:var(--ink);font:16px/1.55 system-ui}
header,form[role=search]{display:flex;align-items:center;gap:12px}
header{justify-content:space-between;padding:24px 0;border-bottom:1px solid var(--rule)}
.brand{font:italic bold 28px Georgia}
a,summary{color:inherit;cursor:pointer;text-underline-offset:4px}
.brand,.note,.primary{text-decoration:none}
main{padding:36px 0}
h1{font:normal clamp(34px,6vw,54px)/1.1 Georgia;letter-spacing:-.035em;margin:18px 0 30px;overflow-wrap:anywhere}
button,.primary,input,textarea{font:inherit;border-radius:8px;padding:10px 16px;background:white;color:inherit;border:1px solid var(--rule)}
input,textarea{width:100%;min-width:0}
textarea{resize:vertical}
label{display:block;margin-bottom:20px}
label input,textarea{display:block;margin-top:6px}
button,.primary{cursor:pointer;font-weight:600;display:inline-block}
.primary{background:var(--ink);color:white;border-color:transparent}
button:hover,.primary:hover{background:#34634f;color:white}
button+a{margin-left:16px}
.note{display:grid;grid-template-columns:58px minmax(0,1fr) 22px;gap:14px;padding:22px 8px;border-top:1px solid var(--rule)}
.note:hover{background:#eceee1}
.note p{margin:6px 0 0;color:#55655e}
.note p,.note strong{display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.note strong{font:normal 25px Georgia}
.note b,.note span{color:#a84c2a}
.note span,.summary,footer{font:13px/2 ui-monospace,monospace}
article p{white-space:pre-wrap;overflow-wrap:anywhere;font:21px/1.65 Georgia;margin-bottom:36px}
#print,#remove{margin-left:18px}
#remove{color:#963820}
#delete button{display:none}
@media print{header,footer,main>a,form{display:none}}
[role=alert]{color:#963820}
footer{border-top:1px solid var(--rule);padding:18px 0;color:#657068}
`;
