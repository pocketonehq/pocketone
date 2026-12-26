// The list of collections: finding one, how many records each has, and pinning some to the top, kept in this browser
// under the same name as in PocketBase's own dashboard.
{
  const key = 'pbPinnedCollections', box = document.querySelector('[data-find]'), system = document.querySelector('.system')
  const own = document.querySelector('[data-own] tbody') // there's none when the app has no collection yet
  const rows = [...document.querySelectorAll('tr[data-id]')].map((tr) => ({ tr, home: tr.parentElement, text: [...[...tr.cells].map((td) => td.firstChild.textContent), tr.dataset.id].join(' ').toLowerCase() }))
  const saved = () => { try { return JSON.parse(localStorage.getItem(key)) || [] } catch { return [] } }

  function draw() {
    const pinned = saved(), word = box.value.replaceAll(' ', '').toLowerCase()
    const first = []
    for (const { tr, home, text } of rows) {
      const on = pinned.includes(tr.dataset.id), button = tr.querySelector('button')
      if (on) first.push(tr)
      home.append(tr) // the rows go through in order, so each table keeps it
      tr.toggleAttribute('data-pinned', on)
      button.replaceChildren(uiIcon(on ? 'pin-off' : 'pin'))
      button.title = on ? 'Unpin' : 'Pin to the top'
      button.ariaLabel = `${on ? 'Unpin' : 'Pin'} ${tr.querySelector('a').textContent}`
      tr.hidden = !text.includes(word)
    }
    ;(own ?? rows[0]?.home)?.prepend(...first)
    for (const table of document.querySelectorAll('.collections .scroll')) table.hidden = ![...table.querySelectorAll('tbody tr')].some((tr) => !tr.hidden)
    document.querySelector('.none').hidden = rows.some(({ tr }) => !tr.hidden)
    system.hidden = system.querySelector('.scroll').hidden
  }

  for (const { tr } of rows) {
    const count = tr.insertCell(), cell = tr.insertCell(), button = document.createElement('button')
    count.className = 'num'
    button.type = 'button'
    button.className = 'button small icon-only pin'
    button.addEventListener('click', () => {
      const pinned = saved(), id = tr.dataset.id
      localStorage.setItem(key, JSON.stringify(pinned.includes(id) ? pinned.filter((x) => x !== id) : [...pinned, id]))
      draw()
      button.focus()
    })
    cell.className = 'end'
    cell.append(button)
  }
  for (const head of document.querySelectorAll('.collections thead tr')) {
    head.insertAdjacentHTML('beforeend', '<th scope="col" class="num">Records</th><th scope="col" class="end"><span class="unseen">Pin</span></th>')
  }

  // the numbers come after the page: counting a big collection takes a while
  const counted = {}
  async function count(which) {
    if (counted[which]) return
    counted[which] = true
    const res = await fetch('/_/collections/counts' + which).catch(() => {})
    if (!res?.ok) return
    const counts = await res.json()
    for (const { tr } of rows) if (tr.dataset.id in counts) tr.querySelector('.num').textContent = counts[tr.dataset.id].toLocaleString('en-US')
  }
  if (own) count('')
  system.addEventListener('toggle', () => { if (system.open) count('?system=1') })
  if (system.open || rows.some(({ tr, home }) => saved().includes(tr.dataset.id) && system.contains(home))) count('?system=1')

  // looking for one opens the system ones, and they close again after it
  let was = system.open && !box.value
  box.addEventListener('input', () => {
    if (box.value) system.open = true
    else system.open = was
    draw()
  })
  system.querySelector('summary').addEventListener('click', () => { if (!box.value) was = !system.open })
  box.form.addEventListener('submit', (e) => {
    e.preventDefault()
    const found = [...document.querySelectorAll('.collections tr[data-id]')].filter((tr) => !tr.hidden)
    if (box.value && found.length === 1) found[0].querySelector('a').click()
  })
  addEventListener('pageshow', draw)
}
