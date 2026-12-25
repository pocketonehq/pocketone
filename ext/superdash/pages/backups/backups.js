// While a backup or a restore runs ([data-busy]), asks every few seconds whether it's done, then opens the list. After a
// restore the app restarts, so no answer means: ask again.
{
  const list = '/_/backups/'
  async function done() {
    try {
      const res = await fetch(list)
      return res.status < 500 && !new DOMParser().parseFromString(await res.text(), 'text/html').querySelector('[data-busy]')
    } catch {
      return false
    }
  }
  async function wait() {
    if (await done()) location.replace(list)
    else setTimeout(wait, 3500)
  }
  if (document.querySelector('[data-busy]')) setTimeout(wait, 3500)

  // <form data-once="Uploading…">: can't be sent twice
  for (const form of document.querySelectorAll('[data-once]')) {
    const button = form.querySelector('button:not([type=button])'), text = button.textContent
    form.addEventListener('submit', () => { button.disabled = true; button.textContent = form.dataset.once })
    addEventListener('pageshow', () => { button.disabled = false; button.textContent = text }) // back from the next page
  }

  // <button data-cron="0 0 * * *">: a ready-made schedule
  for (const button of document.querySelectorAll('[data-cron]')) {
    button.addEventListener('click', () => {
      const input = document.getElementById('backups.cron')
      input.value = button.dataset.cron
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
  }
}
