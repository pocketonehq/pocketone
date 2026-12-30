// Links made for PocketBase's own dashboard look like /_/#/..., and what's after # doesn't reach the server.
{
  // Going to PocketBase's own dashboard. Browsers may keep its extensions.js for two weeks, and an old one has no way back.
  const fresh = () => fetch('/_/extensions.js', { cache: 'reload' }).catch(() => {})
  document.querySelector('[action="/_/switch"]')?.addEventListener('submit', async (e) => {
    e.preventDefault()
    await fresh()
    e.target.requestSubmit(e.submitter) // submit() would leave out the button's value
  }, { once: true })

  // PocketBase's own dashboard can be signed in here too: it keeps its token in this browser (../stock/main.js)
  document.querySelector('[action="/_/logout"]')?.addEventListener('submit', () => localStorage.removeItem('__pb_superusers__/_'))
  sessionStorage.removeItem('superdash')

  const query = (values) => {
    const set = Object.entries(values).filter(([, v]) => v)
    return set.length ? '?' + new URLSearchParams(set) : ''
  }
  const moved = {
    '/collections': (q) => {
      const name = q.get('collection'), record = q.get('record')
      if (!name) return 'collections/'
      return `collections/${encodeURIComponent(name)}` + (record ? '/records/' + encodeURIComponent(record) : '/' + query({ q: q.get('filter'), sort: q.get('sort') }))
    },
    '/logs': (q) => 'logs/' + (q.get('logId') ? encodeURIComponent(q.get('logId')) : query({ q: q.get('filter'), superusers: Number(q.get('superuserRequests')) ? '1' : '' })),
    '/settings': () => 'application/',
    '/settings/mail': () => 'mail/',
    '/settings/storage': () => 'storage/',
    '/settings/backups': () => 'backups/',
    '/settings/crons': () => 'crons/',
    '/settings/export-collections': () => 'schema/export',
    '/settings/import-collections': () => 'schema/export/import',
    '/settings/sql': () => 'sql/',
    '/login': () => 'login',
    '/request-password-reset': () => 'login/forgot',
  }
  function followHash() {
    const hash = location.hash
    if (!hash.startsWith('#/') || hash.length < 3) return
    const [, action, token] = hash.match(/^#\/(?:auth\/(?=confirm))?(confirm-verification|confirm-password-reset|confirm-email-change|pbinstall)\/([^/?]+)/) ?? []
    const [path, search] = hash.slice(1).split('?')
    const to = moved[path.replace(/\/$/, '')]
    const again = new URLSearchParams(location.search).has('classic') // the build hasn't got PocketBase's own
    history.replaceState(null, '', location.pathname + (again ? '' : location.search))
    if (to) return location.replace('/_/' + to(new URLSearchParams(search)))
    // a page that only PocketBase's own dashboard has opens there, and the choice of dashboard stays as it is
    if (!token) return again || fresh().then(() => location.replace('/_/?classic' + hash))
    // the links in emails, and the one to set up a new app: the token is posted, so it's in no address
    const form = document.createElement('form'), input = document.createElement('input')
    form.method = 'post'
    form.action = '/_/login/' + action
    form.hidden = true
    input.name = 'token'
    input.value = token
    form.append(input)
    document.documentElement.append(form)
    form.submit()
  }
  addEventListener('hashchange', followHash)
  followHash()
}

// <input type="password" data-reveal>: a button shows what's typed
for (const input of document.querySelectorAll('[data-reveal]')) {
  const button = document.createElement('button'), row = document.createElement('div'), focused = input === document.activeElement
  button.type = 'button'
  button.className = 'small'
  button.textContent = 'Show'
  button.setAttribute('aria-label', 'Show password')
  button.setAttribute('aria-pressed', 'false')
  button.addEventListener('click', () => {
    const show = input.type === 'password'
    input.type = show ? 'text' : 'password'
    button.setAttribute('aria-pressed', String(show))
  })
  row.className = 'reveal'
  input.replaceWith(row)
  row.append(input, button)
  if (focused) input.focus() // moving it took the focus away
}

// Light, Dark and Auto in the account's menu, without loading the page again: it may have changes that aren't saved.
document.querySelector('.scheme')?.addEventListener('submit', async (e) => {
  e.preventDefault()
  const { value } = e.submitter
  const res = await fetch(e.target.action, { method: 'POST', body: new URLSearchParams({ scheme: value }), redirect: 'manual' })
  if (res.type !== 'opaqueredirect') return
  if (value) document.documentElement.dataset.scheme = value
  else delete document.documentElement.dataset.scheme
  for (const b of e.target.querySelectorAll('button')) b.setAttribute('aria-pressed', String(b === e.submitter))
})

// uiIcon('pin'): an icon for a script to add, one the page drew or named with ui.icons()
const uiIcon = (name) => {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), use = document.createElementNS(svg.namespaceURI, 'use')
  svg.setAttribute('class', 'icon')
  svg.setAttribute('aria-hidden', 'true')
  use.setAttribute('href', '#i-' + name)
  svg.append(use)
  return svg
}

// The rest is what any page can use. Every page works without it, except where its own text says so.

// <form data-unsaved>: leaving it with changes asks first
{
  const form = document.querySelector('form[data-unsaved]')
  let dirty = false
  const mark = (is) => { dirty = is; form.toggleAttribute('data-dirty', is) } // its buttons then stay in view
  form?.addEventListener('input', (e) => { if (!e.target.matches('[data-pick]')) mark(true) })
  form?.addEventListener('submit', (e) => { if (!e.submitter?.matches('[data-stay]')) mark(false) }) // data-stay saves nothing
  window.unsavedChanges = () => dirty // for the page around a panel (panel.js)
  window.savedChanges = () => { dirty = false }
  addEventListener('beforeunload', (e) => { if (dirty) e.preventDefault() })
}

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
  button.dataset.said = 'Copied' // shown above the button, which may be an icon
  document.querySelector('[data-copied]').textContent = 'Copied'
  setTimeout(() => {
    delete button.dataset.said
    document.querySelector('[data-copied]').textContent = ''
  }, 1500)
})

// A search's filters: choosing one searches
addEventListener('change', (e) => {
  if (e.target.matches('form[role=search] :is(select,[type=checkbox])') && !e.target.closest('.menu')) e.target.form.requestSubmit()
})

// Tabs that scroll sideways (a narrow window) start with the current one in view.
for (const tab of document.querySelectorAll('.tabs [aria-current],.groups [aria-current]')) {
  const row = tab.closest('.groups') ?? tab.closest('ul'), at = tab.getBoundingClientRect(), box = row.getBoundingClientRect()
  row.scrollLeft += at.left - box.left - (box.width - at.width) / 2
}

// A menu (ui.menu) closes on a click anywhere else and on Escape. It opens and closes without this.
{
  const open = () => document.querySelectorAll('details.menu[open]')
  // In a table the frame that scrolls sideways would cut it off, so there it's placed over the page.
  for (const menu of document.querySelectorAll('.scroll details.menu')) menu.classList.add('over')
  // it opens under its button's left edge, and the other way only where it would leave the window
  addEventListener('toggle', (e) => {
    const menu = e.target
    if (!menu.matches?.('details.menu') || !menu.open) return
    const list = menu.lastElementChild, at = menu.getBoundingClientRect(), wide = document.documentElement.clientWidth
    menu.classList.remove('to-left', 'to-top')
    if (menu.matches('.over')) Object.assign(list.style, { left: at.left + 'px', top: at.bottom + 4 + 'px' })
    const box = list.getBoundingClientRect()
    const left = box.right > wide - 8 && box.width < at.right, top = box.bottom > innerHeight - 8 && box.height < at.top
    if (menu.matches('.over')) Object.assign(list.style, { left: (left ? at.right - box.width : at.left) + 'px', top: (top ? at.top - 4 - box.height : at.bottom + 4) + 'px' })
    else {
      menu.classList.toggle('to-left', left)
      menu.classList.toggle('to-top', top)
    }
  }, true)
  const shut = () => { for (const menu of open()) if (menu.matches('.over')) menu.open = false } // it doesn't follow its button
  addEventListener('scroll', shut, true)
  addEventListener('resize', shut)
  addEventListener('click', (e) => { for (const menu of open()) if (!menu.contains(e.target)) menu.open = false })
  addEventListener('keydown', (e) => {
    if (e.key !== 'Escape') return
    for (const menu of open()) {
      menu.open = false
      menu.querySelector('summary').focus()
      e.preventDefault() // a panel around it stays open
    }
  })
}

// <button data-stay>: sends its form without leaving the page, and shows the answer's data-result (_private/result.ets)
addEventListener('submit', async (e) => {
  const button = e.submitter
  if (!button?.matches('[data-stay]')) return
  e.preventDefault()
  const here = e.target.querySelector('[data-result]') ?? document.querySelector('[data-result]')
  const data = new FormData(e.target, button) // before it's disabled, which would leave the button out
  button.disabled = true
  here.textContent = 'Working…'
  try {
    // not e.target.action: with a button named action, that's the button
    const res = await fetch(e.target.getAttribute('action') ?? '', { method: 'POST', body: e.target.enctype === 'multipart/form-data' ? data : new URLSearchParams(data) })
    const page = new DOMParser().parseFromString(await res.text(), 'text/html')
    const said = page.querySelector('[data-result]')
    here.replaceChildren(...(said?.childNodes.length ? said : page.querySelector('[role=alert]') ?? page.querySelector('main') ?? page.body).childNodes)
  } catch {
    here.textContent = "The app didn't answer. Try again."
  }
  button.disabled = false
})
