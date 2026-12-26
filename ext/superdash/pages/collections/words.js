// Suggestions while a filter, a rule or a view's query is typed, and a collection's recent searches.
// data-words="filter|rule|sql|log" is on an input, or on a form for the code in it; data-collection is the id of its collection.
{
  const macros = ['@now', '@second', '@minute', '@hour', '@weekday', '@day', '@month', '@year', '@yesterday', '@tomorrow', '@todayStart', '@todayEnd', '@monthStart', '@monthEnd', '@yearStart', '@yearEnd']
  const request = ['@request.context', '@request.method', '@request.query.', '@request.body.', '@request.headers.', '@request.auth.collectionId', '@request.auth.collectionName']
  const sql = 'SELECT,FROM,WHERE,LEFT JOIN,INNER JOIN,ON,AS,GROUP BY,HAVING,ORDER BY,ASC,DESC,LIMIT,OFFSET,WITH,NOT,IN,AND,OR,EXISTS,LIKE,CAST,REAL,DECIMAL,NUMERIC,INT,TEXT,BOOL,CREATE,UNIQUE,INDEX'.split(',')
  const lower = ['text', 'email', 'editor']

  // The names under a collection: its fields and, one step deeper, those of the records they point to and of the ones that
  // point to it.
  function under(all, c, prefix, deeper) {
    const out = []
    for (const f of c.fields) {
      out.push(prefix + f.name)
      if (prefix === '@request.body.') out.push(`${prefix}${f.name}:changed`, `${prefix}${f.name}:isset`)
      if (lower.includes(f.type)) out.push(`${prefix}${f.name}:lower`)
      if (f.many) out.push(`${prefix}${f.name}:each`, `${prefix}${f.name}:length`)
      if (deeper && f.to) out.push(...under(all, all.find((x) => x.id === f.to), `${prefix}${f.name}.`))
    }
    if (deeper) for (const from of all) for (const f of from.fields) if (f.to === c.id) out.push(...under(all, from, `${prefix}${from.name}_via_${f.name}.`))
    return out
  }

  /** The collection a relation leads to, by its name or as <collection>_via_<field>. */
  function through(all, c, name) {
    const to = c.fields.find((f) => f.name === name)?.to
    return all.find((x) => (to ? x.id === to : x.fields.some((f) => f.to === c.id && `${x.name}_via_${f.name}` === name)))
  }

  /** The names that can come where word is, in lists: the likeliest first. */
  function names(all, kind, id, word) {
    if (kind === 'sql') return [sql, all.map((c) => c.name), [...new Set(all.flatMap((c) => c.fields.map((f) => f.name)))]]
    if (kind === 'log') return [['id', 'level', 'message', 'created', 'data.']]
    const c = all.find((x) => x.id === id), accounts = all.filter((x) => x.auth && !x.system)
    const [first, second, ...rest] = word.split('.').slice(0, -1)
    let from, path
    if (first === undefined || (first[0] === '@' && second === undefined)) {
      return [under(all, c, '', true), macros, ...(kind === 'rule' ? [
        request, accounts.flatMap((x) => under(all, x, '@request.auth.')), under(all, c, '@request.body.'), all.filter((x) => !x.system).map((x) => `@collection.${x.name}.`),
      ] : [])]
    }
    if (first[0] !== '@') [from, path] = [[c], second === undefined ? [first] : [first, second, ...rest]]
    else if (first === '@collection') [from, path] = [all.filter((x) => x.name === second.split(':')[0]), rest]
    else [from, path] = [second === 'auth' ? accounts : second === 'body' ? [c] : [], rest]
    for (const name of path) from = from.flatMap((x) => through(all, x, name) ?? [])
    return [from.flatMap((x) => under(all, x, word.slice(0, word.lastIndexOf('.') + 1), true))]
  }

  /** The word that ends at the caret; none inside quotes. */
  function typed(text) {
    const open = text.replace(/"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'/g, '')
    return /["']/.test(open) ? '' : /[@\w.:]+$/.exec(text)?.[0] ?? ''
  }

  function suggest(all, kind, id, word) {
    const w = word.toLowerCase()
    const found = names(all, kind, id, word).flatMap((list) => [...new Set(list)].filter((n) => n.toLowerCase().includes(w)).sort((a, b) => a.length - b.length)).slice(0, 30)
    return found.length === 1 && found[0] === word ? [] : found
  }

  let all // the collections, asked for once
  const load = () => (all ??= fetch('/_/collections/filter-words').then((res) => (res.ok ? res.json() : [])))

  let boxes = 0
  function attach(input, kind, id) {
    const list = document.createElement('ul')
    list.id = `words-${++boxes}`
    list.className = 'words'
    list.role = 'listbox'
    list.ariaLabel = 'Suggestions'
    list.hidden = true
    const place = document.createElement('div')
    place.className = 'words-place'
    input.after(place)
    place.append(list)
    input.setAttribute('aria-autocomplete', 'list')
    input.setAttribute('aria-controls', list.id)
    input.autocomplete = 'off'
    let at = -1, asked = 0

    const close = () => { asked++; list.hidden = true; at = -1; input.removeAttribute('aria-activedescendant') }
    function mark(i) {
      at = i
      ;[...list.children].forEach((li, j) => li.setAttribute('aria-selected', j === i))
      input.setAttribute('aria-activedescendant', list.children[i].id)
      list.children[i].scrollIntoView({ block: 'nearest' })
    }
    function pick(li) {
      const end = input.selectionStart, start = end - typed(input.value.slice(0, end)).length
      input.setRangeText(li.textContent, start, end, 'end')
      input.dispatchEvent(new Event('input', { bubbles: true }))
      if (li.textContent.endsWith('.')) open()
      else close()
    }
    async function open() {
      close()
      const me = asked
      const word = typed(input.value.slice(0, input.selectionStart))
      if (!word || input.selectionStart !== input.selectionEnd) return
      const found = suggest(kind === 'log' ? [] : await load(), kind, id, word)
      if (me !== asked || !found.length) return
      list.replaceChildren(...found.map((name, i) => {
        const li = document.createElement('li')
        li.id = `${list.id}-${i}`
        li.role = 'option'
        li.textContent = name
        li.setAttribute('aria-selected', 'false')
        return li
      }))
      list.hidden = false
      list.scrollTop = 0
    }
    input.addEventListener('input', (e) => { if (e.isTrusted) open() })
    input.addEventListener('blur', close)
    input.addEventListener('keydown', (e) => {
      if (list.hidden || e.isComposing) return
      const n = list.children.length
      if (e.key === 'ArrowDown') mark((at + 1) % n)
      else if (e.key === 'ArrowUp') mark(at <= 0 ? n - 1 : at - 1)
      else if (e.key === 'Tab' && !e.shiftKey) pick(list.children[Math.max(at, 0)])
      else if (e.key === 'Enter' && at >= 0) pick(list.children[at])
      else if (e.key === 'Escape') close()
      else return
      e.preventDefault()
    })
    list.addEventListener('pointerdown', (e) => {
      e.preventDefault() // the input keeps the focus
      const li = e.target.closest('li')
      if (li) pick(li)
    })
  }

  for (const el of document.querySelectorAll('[data-words]')) {
    const { words, collection } = el.dataset
    for (const input of el.matches('input,textarea') ? [el] : el.querySelectorAll('textarea.code')) attach(input, words, collection)
  }

  // The last 15 searches that worked, kept in this browser under the same name as in PocketBase's own dashboard.
  const recent = document.querySelector('.recent')
  if (recent) {
    const key = recent.dataset.key ?? 'pbRecordsSearchHistory_' + recent.dataset.collection, box = document.querySelector('[role=search] [name=q]')
    const saved = () => { try { return JSON.parse(localStorage.getItem(key)) || [] } catch { return [] } }
    const without = (q) => saved().filter((x) => x !== q)
    const keep = (searches) => { localStorage.setItem(key, JSON.stringify(searches.slice(0, 15))); draw() }
    const button = (text, click) => {
      const b = document.createElement('button')
      b.type = 'button'
      b.textContent = text
      b.addEventListener('click', click)
      return b
    }
    function draw() {
      const searches = saved()
      recent.hidden = !searches.length
      recent.querySelector('ul').replaceChildren(...searches.map((q) => {
        const li = document.createElement('li'), remove = button('', (e) => { e.stopPropagation(); keep(without(q)) }) // a menu stays open
        remove.append(uiIcon('x'))
        remove.className = 'icon-only'
        remove.title = remove.ariaLabel = `Remove ${q}`
        li.append(button(q, () => { box.value = q; box.form.requestSubmit() }), remove)
        return li
      }))
    }
    if (recent.dataset.search) keep([recent.dataset.search, ...without(recent.dataset.search)])
    else draw()
  }
}
