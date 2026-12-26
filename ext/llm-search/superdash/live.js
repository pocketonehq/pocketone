// Search's pages work without this; reloading them shows how far indexing has got.
{
  // <div data-load="address">: filled with what that page says
  for (const el of document.querySelectorAll('[data-load]')) {
    fetch(el.dataset.load).then(async (res) => { if (res.ok) el.innerHTML = await res.text() })
  }

  // <div data-live>: read again every few seconds while something in it is data-busy
  const region = document.querySelector('[data-live]')
  const controls = () => [...region.querySelectorAll('a,button')]
  const wait = () => {
    if (region?.querySelector('[data-busy]')) setTimeout(look, 3000)
  }
  let shown // what the server said last: a script may have changed the page since
  const look = async () => {
    if (document.hidden || region.querySelector('details[open]') || document.querySelector('dialog[open]')) return wait() // in use
    let now
    try {
      const res = await fetch(location.href)
      now = new DOMParser().parseFromString(await res.text(), 'text/html').querySelector('[data-live]')
      if (!now) return // signed out, or it was deleted
    } catch {
      return wait() // the app is restarting
    }
    if (now.innerHTML !== shown) {
      shown = now.innerHTML
      const at = controls().indexOf(document.activeElement)
      region.replaceChildren(...now.childNodes)
      for (const menu of region.querySelectorAll('.scroll details.menu')) menu.classList.add('over') // as superdash.js does
      if (at >= 0) controls()[at]?.focus({ preventScroll: true })
    }
    wait()
  }
  wait()
}
