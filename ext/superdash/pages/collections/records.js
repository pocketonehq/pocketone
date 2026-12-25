// The record pages work without this, except searching for the records of a relation.
const ticks = [...document.querySelectorAll('td.tick input')]
const all = document.querySelector('[data-all]')
const needs = document.querySelector('[data-needs-tick]')
function count() {
  const n = ticks.filter((t) => t.checked).length
  if (all) all.checked = n > 0 && n === ticks.length
  if (needs) {
    needs.disabled = !n
    needs.textContent = n ? `Delete ${n} selected` : 'Delete selected'
  }
}
all?.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; count() })
for (const t of ticks) t.addEventListener('change', count)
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

// leaving a form with changes asks first
const form = document.querySelector('[data-unsaved]')
let dirty = false
form?.addEventListener('input', (e) => { if (!e.target.matches('[data-pick]')) dirty = true })
form?.addEventListener('submit', () => { dirty = false })
addEventListener('beforeunload', (e) => { if (dirty) e.preventDefault() })
