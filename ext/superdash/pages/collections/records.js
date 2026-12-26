// The record pages work without this, except searching for the records of a relation.
const ticks = [...document.querySelectorAll('td.tick input')]
const all = document.querySelector('[data-all]')
function count() {
  const n = ticks.filter((t) => t.checked).length, said = document.querySelector('[data-ticked]')
  if (all) {
    all.checked = n > 0 && n === ticks.length
    all.indeterminate = n > 0 && n < ticks.length
  }
  if (said && n) said.textContent = `${n} selected`
}
all?.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; count() })
let from = -1
ticks.forEach((tick, i) => tick.addEventListener('click', (e) => { // with Shift, every one since the last
  if (e.shiftKey && from >= 0) for (const t of ticks.slice(Math.min(from, i), Math.max(from, i) + 1)) t.checked = tick.checked
  from = i
  count()
}))
addEventListener('pageshow', count) // going back restores the ticks

// Deleting the ticked ones asks in a panel, which only a link opens: this makes one of the form.
document.querySelector('[data-delete-ticked]')?.addEventListener('click', (e) => {
  const { form } = e.currentTarget, button = e.currentTarget, a = document.createElement('a')
  e.preventDefault()
  a.href = form.getAttribute('action') + '?' + new URLSearchParams(new FormData(form))
  a.title = 'Delete'
  a.className = 'unseen'
  a.dataset.panel = 'small'
  a.addEventListener('focus', () => { a.remove(); button.focus() }) // the panel closed
  form.append(a)
  a.click()
})

// A table wider than its frame keeps its first column in view (collections.css), with a line where the rest goes under it.
for (const frame of document.querySelectorAll('.records .scroll')) {
  frame.addEventListener('scroll', () => frame.toggleAttribute('data-moved', frame.scrollLeft > 0), { passive: true })
}

// What was typed is kept until it's saved (form.js). The page that comes after a form was sent says if it was.
{
  const sent = sessionStorage.getItem('superdash_sent')
  sessionStorage.removeItem('superdash_sent')
  if (sent && /^(Saved|Added) /.test(document.querySelector('.toast')?.textContent.trim())) localStorage.removeItem(sent)
}

// A relation's search box: its answers come as inputs in a list under it, and a chosen one moves to the ones above.
for (const box of document.querySelectorAll('[data-pick]')) {
  const found = box.nextElementSibling, chosen = box.parentElement.previousElementSibling
  const { pick, name, type } = box.dataset
  let timer, last = 0
  box.parentElement.hidden = false
  const options = () => [...found.querySelectorAll('label')]
  const close = () => { last++; clearTimeout(timer); found.hidden = true }
  const point = (to) => { for (const o of options()) o.classList.toggle('on', o === to); to?.scrollIntoView({ block: 'nearest' }) }
  async function search() {
    const me = ++last
    const res = await fetch(`${pick}?${new URLSearchParams({ q: box.value, name, type })}`).catch(() => {})
    if (me !== last) return // an older answer than the one asked for since, or it's closed
    found.innerHTML = res?.ok ? await res.text() : '<p class="wrong">The search failed. Reload the page and try again.</p>'
    for (const input of found.querySelectorAll('input')) {
      if (chosen.querySelector(`input[value="${CSS.escape(input.value)}"]`)) input.closest('label').remove()
      else input.tabIndex = -1 // the arrow keys go through them
    }
    found.hidden = false
  }
  function take(label) {
    const input = label.querySelector('input')
    if (type === 'radio') for (const other of chosen.querySelectorAll('input:not([value=""])')) other.closest('label').remove() // it takes one
    input.removeAttribute('tabindex')
    input.checked = true
    label.classList.remove('on')
    chosen.append(label)
    box.value = ''
    close()
    input.dispatchEvent(new Event('input', { bubbles: true }))
    box.focus({ preventScroll: true })
    close()
  }
  box.addEventListener('focus', () => { if (found.hidden) search() })
  box.addEventListener('click', () => { if (found.hidden) search() })
  box.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(search, 250) })
  box.addEventListener('keydown', (e) => {
    if (e.isComposing) return
    const list = options(), at = list.findIndex((o) => o.classList.contains('on'))
    if (e.key === 'Enter') { if (at >= 0 && !found.hidden) take(list[at]); else search() }
    else if (e.key === 'Escape' && !found.hidden) close()
    else if (e.key === 'ArrowDown' && found.hidden) search()
    else if (e.key === 'ArrowDown' && list.length) point(list[(at + 1) % list.length])
    else if (e.key === 'ArrowUp' && list.length) point(list[at <= 0 ? list.length - 1 : at - 1])
    else return
    e.preventDefault()
  })
  found.addEventListener('mousedown', (e) => { if (!e.target.closest('a')) e.preventDefault() }) // the box keeps the focus
  found.addEventListener('change', (e) => take(e.target.closest('label')))
  box.parentElement.addEventListener('focusout', (e) => { if (!box.parentElement.contains(e.relatedTarget)) close() })
}

// a date in the viewer's own time, on pointing at it
addEventListener('pointerover', (e) => {
  const time = e.target.closest?.('time[datetime]')
  if (time) time.title = `${time.dateTime}\n${new Date(time.dateTime.replace(' ', 'T')).toLocaleString()} here`
})

// Ctrl+S or Cmd+S saves
addEventListener('keydown', (e) => {
  const save = document.querySelector('form[data-unsaved] button.primary')
  if (!(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey || e.key !== 's' || !save || document.querySelector('dialog[open]')) return
  e.preventDefault()
  if (save.form.dataset.draft && !save.form.stay) { // a record's: it stays open
    const stay = document.createElement('input')
    Object.assign(stay, { type: 'hidden', name: 'stay', value: '1' })
    save.form.append(stay)
  }
  save.form.requestSubmit(save)
})
