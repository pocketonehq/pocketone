// The JSON follows the ticks. Without this, a button shows it.
{
  const form = document.getElementById('export'), json = document.getElementById('json')
  const all = form.querySelector('[data-all]'), ticks = [...form.querySelectorAll('[name=id]')]
  document.querySelector('[data-show]').hidden = true
  all.closest('[data-needs-js]').hidden = false

  const system = document.querySelector('[data-system]'), theirs = [...system.closest('details').querySelectorAll('[name=id]')]
  const count = () => {
    const n = ticks.filter((t) => t.checked).length
    all.checked = n === ticks.length
    all.indeterminate = n > 0 && n < ticks.length
    system.textContent = `${theirs.filter((t) => t.checked).length} of ${theirs.length} chosen`
  }
  let last = 0
  async function show() {
    count()
    const me = ++last
    const res = await fetch('?' + new URLSearchParams([...new FormData(form), ['download', '1']]))
    const text = res.ok ? await res.text() : "The JSON couldn't be loaded. Reload the page and try again."
    if (me !== last) return // one asked for since is on its way
    // in colors, as the page drew it (code.js)
    json.replaceChildren(...(res.ok && text.length <= 50_000 ? codeParts(text, 'json').map(([kind, part]) => {
      if (!kind) return part
      const span = document.createElement('span')
      span.className = kind
      span.textContent = part
      return span
    }) : [text]))
  }
  all.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; show() })
  let from = -1
  ticks.forEach((tick, i) => tick.addEventListener('click', (e) => {
    if (e.shiftKey && from >= 0) for (const t of ticks.slice(Math.min(from, i), Math.max(from, i) + 1)) t.checked = tick.checked
    from = i
    show()
  }))
  addEventListener('pageshow', () => { // going back restores the ticks
    if (ticks.some((t) => t.checked !== t.defaultChecked)) show()
    else count()
  })
}
