async function submitRecord(url, values) {
  const error = document.querySelector('[role=alert]');
  error.textContent = '';
  try {
    const response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
      body: JSON.stringify(values)
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error || result.message || 'Could not save changes.');
    location.replace(result.path);
  } catch (e) {
    error.textContent = e.message;
    document.querySelector('button[type=submit]')?.removeAttribute('disabled');
  }
}
document.querySelector('#editor')?.addEventListener('submit', event => {
  event.preventDefault();
  event.submitter.disabled = true;
  submitRecord(event.target.action, Object.fromEntries(new FormData(event.target)));
});
function deleteRecord() {
  submitRecord(document.querySelector('article').dataset.delete, {});
}
