// Ticking entries in the list: all at once, or a range with Shift.
const ticks = [...document.querySelectorAll('td.tick input')]
const all = document.querySelector('[data-all]')
const button = document.querySelector('[data-needs-tick]')
let last = -1
function count() {
  const n = ticks.filter((t) => t.checked).length
  all.checked = n === ticks.length
  button.disabled = !n
  button.textContent = n ? `Download ${n} selected as JSON` : 'Download selected as JSON'
}
if (all) {
  all.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; count() })
  ticks.forEach((tick, i) => tick.addEventListener('click', (e) => {
    if (e.shiftKey && last >= 0) for (const t of ticks.slice(Math.min(i, last), Math.max(i, last) + 1)) t.checked = tick.checked
    last = i
    count()
  }))
  addEventListener('pageshow', count) // going back restores the ticks
}
