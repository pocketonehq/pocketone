// The list of collections: finding one, and pinning some to the top, kept in this browser under the same name as in
// PocketBase's own dashboard.
{
  const key = 'pbPinnedCollections', box = document.querySelector('[data-find]')
  const rows = [...document.querySelectorAll('tr[data-id]')].map((tr) => ({ tr, home: tr.parentElement, text: [...[...tr.cells].map((td) => td.firstChild.textContent), tr.dataset.id].join(' ').toLowerCase() }))
  const pins = document.querySelector('.pins tbody')
  const saved = () => { try { return JSON.parse(localStorage.getItem(key)) || [] } catch { return [] } }

  function draw() {
    const pinned = saved(), word = box.value.replaceAll(' ', '').toLowerCase()
    for (const { tr, home, text } of rows) {
      const on = pinned.includes(tr.dataset.id), button = tr.querySelector('button')
      ;(on ? pins : home).append(tr) // the rows go through in order, so each table keeps it
      button.replaceChildren(uiIcon(on ? 'pin-off' : 'pin'))
      button.title = on ? 'Unpin' : 'Pin'
      button.ariaLabel = `${button.title} ${tr.querySelector('a').textContent}`
      tr.hidden = !text.includes(word)
    }
    let shown = false
    for (const group of document.querySelectorAll('.group-of')) {
      group.hidden = ![...group.querySelectorAll('tbody tr')].some((tr) => !tr.hidden)
      shown ||= !group.hidden
    }
    document.querySelector('.none').hidden = shown
  }

  for (const { tr } of rows) {
    const button = document.createElement('button')
    button.type = 'button'
    button.className = 'button small icon-only'
    button.addEventListener('click', () => {
      const pinned = saved(), id = tr.dataset.id
      localStorage.setItem(key, JSON.stringify(pinned.includes(id) ? pinned.filter((x) => x !== id) : [...pinned, id]))
      draw()
      button.focus()
    })
    const cell = tr.insertCell()
    cell.className = 'end'
    cell.append(button)
  }
  for (const head of document.querySelectorAll('.group-of thead tr')) head.insertCell().innerHTML = '<span class="unseen">Pin</span>'
  box.hidden = false
  box.addEventListener('input', draw)
  addEventListener('pageshow', draw)
}
