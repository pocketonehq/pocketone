// Links made for PocketBase's own dashboard (password resets, email confirmations, first setup) look like /_/#/...
if (location.hash.startsWith('#/') && location.hash.length > 2) location.replace('/_classic/' + location.hash)

// The rest is what any page can use. Every page works without it, except where its own text says so.

// <form data-unsaved>: leaving it with changes asks first
const unsaved = document.querySelector('form[data-unsaved]')
let dirty = false
unsaved?.addEventListener('input', (e) => { if (!e.target.matches('[data-pick]')) dirty = true })
unsaved?.addEventListener('submit', (e) => { if (!e.submitter?.matches('[data-stay]')) dirty = false }) // data-stay saves nothing
addEventListener('beforeunload', (e) => { if (dirty) e.preventDefault() })

// data-show-if="<name of a checkbox>": shown while it's ticked. What's hidden is still sent.
function showIf() {
  for (const el of document.querySelectorAll('[data-show-if]')) {
    const box = document.getElementsByName(el.dataset.showIf)[0]
    el.hidden = !!box && !box.checked
    for (const input of el.querySelectorAll('[required],[data-required]')) {
      input.dataset.required = ''
      input.required = !el.hidden
    }
  }
}
addEventListener('change', showIf)
showIf()

// <button data-copy="...">, or data-copy-from="<id>" for an element's text
addEventListener('click', async (e) => {
  const button = e.target.closest('[data-copy],[data-copy-from]')
  if (!button) return
  const from = document.getElementById(button.dataset.copyFrom)
  await navigator.clipboard.writeText(from ? (from.value ?? from.textContent) : button.dataset.copy)
  const was = button.textContent
  button.textContent = 'Copied'
  setTimeout(() => { button.textContent = was }, 1500)
})

// <button data-stay>: sends its form without leaving the page, and shows the answer's data-result (_private/result.ets)
addEventListener('submit', async (e) => {
  const button = e.submitter
  if (!button?.matches('[data-stay]')) return
  e.preventDefault()
  const here = e.target.querySelector('[data-result]') ?? document.querySelector('[data-result]')
  button.disabled = true
  here.textContent = 'Working…'
  try {
    const data = new FormData(e.target, button)
    const res = await fetch(e.target.action, { method: 'POST', body: e.target.enctype === 'multipart/form-data' ? data : new URLSearchParams(data) })
    const page = new DOMParser().parseFromString(await res.text(), 'text/html')
    const said = page.querySelector('[data-result]')
    here.replaceChildren(...(said?.childNodes.length ? said : page.querySelector('[role=alert]') ?? page.querySelector('main') ?? page.body).childNodes)
  } catch {
    here.textContent = "The app didn't answer. Try again."
  }
  button.disabled = false
})
