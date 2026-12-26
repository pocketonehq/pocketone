// What Bulk Mail's pages add in the browser. They work without it: reload for fresh progress.
{
  // data-live: parts of a page that change while mail goes out. One of them says how often to read them again, in seconds,
  // for as long as it should. What's typed elsewhere on the page stays.
  const every = () => Math.max(...[...document.querySelectorAll('[data-live]')].map((el) => Number(el.dataset.live)), 0)
  const locked = (page) => !!page.querySelector('fieldset:disabled')
  async function refresh() {
    if (!document.hidden) {
      try {
        const res = await fetch(location.href)
        if (res.ok && !res.redirected) {
          const page = new DOMParser().parseFromString(await res.text(), 'text/html')
          if (locked(document) && !locked(page)) return location.reload() // it can be changed again
          for (const el of document.querySelectorAll('[data-live]')) {
            const now = page.getElementById(el.id)
            if (now && now.outerHTML !== el.outerHTML && !el.contains(document.activeElement)) el.replaceWith(now)
          }
        }
      } catch {} // the app is restarting, say: the next read tells
    }
    later()
  }
  const later = () => every() && setTimeout(refresh, every() * 1000)
  later()

  // A form sent to a new tab leaves this page as it was, unsaved.
  document.addEventListener('submit', (e) => {
    if (e.submitter?.formTarget === '_blank') setTimeout(() => e.target.dispatchEvent(new Event('input', { bubbles: true })))
  })

  // What a button here saves first opens in a panel after that: the server sends back ?open=<name>, and the link with that
  // data-open is clicked. In a narrow window, and without this script, it goes to the page itself.
  if (window === parent) {
    document.addEventListener('submit', (e) => {
      if (innerWidth >= 760 && e.submitter?.matches('[data-then]')) e.submitter.value += '-panel'
    })
    const here = new URL(location), open = here.searchParams.get('open')
    if (open) {
      here.searchParams.delete('open')
      history.replaceState(null, '', here)
      document.querySelector(`[data-open="${CSS.escape(open)}"]`)?.click()
    }
  }

  // The audience form: another collection has its own address fields, and the old one's filter doesn't fit it.
  const audience = document.querySelector('[data-addresses]')
  audience?.elements.collection.addEventListener('change', () => {
    const { collection, email_field, filter } = audience.elements
    const names = JSON.parse(audience.dataset.addresses)[collection.value] ?? []
    email_field.replaceChildren(...names.map((name) => new Option(name)))
    filter.value = ''
  })

  // <button data-more=".group">: another empty one after the last
  for (const button of document.querySelectorAll('[data-more]')) {
    button.hidden = false
    button.addEventListener('click', () => {
      const last = [...document.querySelectorAll(button.dataset.more)].at(-1), more = last.cloneNode(true)
      const n = document.querySelectorAll(button.dataset.more).length
      for (const input of more.querySelectorAll('input,textarea')) input.value = ''
      for (const input of more.querySelectorAll('[id]')) { // each has its own label
        const id = input.id.replace(/\d+$/, n)
        more.querySelector(`[for="${input.id}"]`).htmlFor = id
        input.id = id
      }
      more.querySelector('legend').textContent = 'New variable'
      last.after(more)
      more.querySelector('input').focus()
    })
  }
}
