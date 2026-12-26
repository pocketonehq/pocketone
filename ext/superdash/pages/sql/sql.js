// Recent queries, sorting, the rest of a long result, and the CSV. Queries run without this.
{
  const form = document.getElementById('console'), box = document.getElementById('query')

  form.addEventListener('submit', ({ submitter }) => {
    const buttons = [...form.querySelectorAll('button')], label = submitter.lastChild, was = label.textContent // after its icon
    // after the form is read, so the button that was pressed is still sent
    setTimeout(() => { for (const b of buttons) b.disabled = true; label.textContent = 'Working…' })
    // back to this page as it was left
    addEventListener('pageshow', () => { for (const b of buttons) b.disabled = false; label.textContent = was }, { once: true })
  })

  // Cmd or Ctrl and Enter runs it
  const keys = document.querySelector('[data-keys]')
  if (keys) {
    keys.textContent = /Mac|iP/.test(navigator.platform) ? '⌘ Enter' : 'Ctrl + Enter'
    keys.hidden = false
    box.addEventListener('keydown', (e) => {
      if (e.key !== 'Enter' || !(e.metaKey || e.ctrlKey)) return
      e.preventDefault()
      form.requestSubmit(form.querySelector('.primary'))
    })
  }

  // The last 10 queries that ran, kept in this browser under the same name as in PocketBase's own dashboard.
  const key = 'pbSQLConsoleHistory', recent = document.getElementById('recent')
  const saved = () => { try { return JSON.parse(localStorage.getItem(key)) || [] } catch { return [] } }
  const loose = (s) => s.replace(/[\s;]/g, '').toUpperCase()
  const without = (query) => saved().filter((q) => loose(q) !== loose(query))
  function keep(list) {
    localStorage.setItem(key, JSON.stringify(list.slice(0, 10)))
    draw()
  }
  function button(content, label, click, kind = '') {
    const b = document.createElement('button')
    b.type = 'button'
    b.className = kind
    b.append(content)
    if (label) {
      b.setAttribute('aria-label', label)
      b.title = label
    }
    b.addEventListener('click', click)
    return b
  }
  function draw() {
    recent.querySelector('ul').replaceChildren(...saved().map((q) => {
      const li = document.createElement('li'), text = document.createElement('span')
      text.textContent = q.slice(0, 500)
      li.append(
        button(text, '', () => { box.value = q; box.dispatchEvent(new Event('input', { bubbles: true })); recent.open = false; box.focus() }),
        button(uiIcon('x'), 'Remove ' + q.slice(0, 80), () => keep(without(q)), 'icon-only'))
      return li
    }))
  }
  if (recent) {
    recent.hidden = false
    draw()
  }
  if (form.matches('[data-ran]')) keep([box.value, ...without(box.value)])

  const data = document.getElementById('result')
  if (data) {
    const { columns, rows } = JSON.parse(data.textContent)
    const body = document.querySelector('#rows tbody'), rest = document.getElementById('rest'), csv = document.getElementById('csv')
    let shown = body.rows.length, sorted = rows, at = -1, down = false
    const show = () => body.replaceChildren(...sorted.slice(0, shown).map((row) => {
      const tr = document.createElement('tr')
      for (const v of row) tr.insertCell().textContent = v === null ? 'NULL' : v.length > 2000 ? v.slice(0, 2000) + '…' : v
      return tr
    }))
    const compare = (a, b) => (a === b ? 0 : a === null ? -1 : b === null ? 1 : a.localeCompare(b))

    const heads = [...document.querySelectorAll('#rows thead th')]
    heads.forEach((th, i) => {
      th.replaceChildren(button(columns[i], '', () => {
        down = at === i && !down
        at = i
        sorted = rows.toSorted((a, b) => (down ? compare(b[i], a[i]) : compare(a[i], b[i])))
        heads.forEach((other, j) => {
          other.firstChild.replaceChildren(columns[j], ...(j === i ? [uiIcon(down ? 'arrow-down' : 'arrow-up')] : []))
          if (j === i) other.setAttribute('aria-sort', down ? 'descending' : 'ascending')
          else other.removeAttribute('aria-sort')
        })
        show()
      }, 'link'))
    })
    if (rest) {
      rest.hidden = false
      rest.addEventListener('click', () => { shown = rows.length; rest.remove(); show() })
    }
    if (csv) {
      csv.hidden = false
      csv.addEventListener('click', () => {
        const text = [columns, ...sorted].map((row) => row.map((v) => '"' + String(v).replaceAll('"', '""') + '"').join(',')).join('\n')
        const a = document.createElement('a')
        a.href = URL.createObjectURL(new Blob([text], { type: 'text/csv;charset=utf-8' }))
        a.download = `export_${new Date().toISOString().replace(/[-:.]/g, '')}.csv`
        a.click()
        setTimeout(() => URL.revokeObjectURL(a.href), 1000)
      })
    }
  }
}
