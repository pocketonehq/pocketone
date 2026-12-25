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
  const look = async () => {
    if (document.hidden) return wait()
    let now
    try {
      const res = await fetch(location.href)
      now = new DOMParser().parseFromString(await res.text(), 'text/html').querySelector('[data-live]')
      if (!now) return // signed out, or it was deleted
    } catch {
      return wait() // the app is restarting
    }
    if (now.innerHTML !== region.innerHTML) {
      const at = controls().indexOf(document.activeElement)
      region.replaceChildren(...now.childNodes)
      if (at >= 0) controls()[at]?.focus({ preventScroll: true })
    }
    wait()
  }
  wait()
}
