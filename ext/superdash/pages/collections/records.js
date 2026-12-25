// The record pages work without this, except searching for the records of a relation.
const ticks = [...document.querySelectorAll('td.tick input')]
const all = document.querySelector('[data-all]')
const needs = [...document.querySelectorAll('[data-needs-tick]')]
function count() {
  const n = ticks.filter((t) => t.checked).length
  if (all) all.checked = n > 0 && n === ticks.length
  for (const b of needs) {
    b.disabled = !n
    b.textContent = b.textContent.replace(/ (\d+ )?selected/, n ? ` ${n} selected` : ' selected')
  }
}
all?.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; count() })
let from = -1
ticks.forEach((tick, i) => tick.addEventListener('click', (e) => { // with Shift, every one since the last
  if (e.shiftKey && from >= 0) for (const t of ticks.slice(Math.min(from, i), Math.max(from, i) + 1)) t.checked = tick.checked
  from = i
  count()
}))
addEventListener('pageshow', count) // going back restores the ticks

// a relation's search box: its answers come as inputs, and a ticked one moves to the chosen ones
for (const box of document.querySelectorAll('[data-pick]')) {
  const chosen = box.previousElementSibling, found = box.nextElementSibling
  let timer, last = 0
  async function search() {
    const me = ++last
    const { pick, name, type } = box.dataset
    const res = await fetch(`${pick}?${new URLSearchParams({ q: box.value, name, type })}`)
    if (me !== last) return // an older answer than the one asked for since
    found.innerHTML = res.ok ? await res.text() : '<p class="wrong">The search failed. Reload the page and try again.</p>'
    for (const input of found.querySelectorAll('input')) if (chosen.querySelector(`input[value="${CSS.escape(input.value)}"]`)) input.closest('label').remove()
  }
  box.addEventListener('focus', () => { if (!found.childElementCount) search() })
  box.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(search, 250) })
  box.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); search() } })
  found.addEventListener('change', (e) => chosen.append(e.target.closest('label')))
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
  save.form.requestSubmit(save)
})
