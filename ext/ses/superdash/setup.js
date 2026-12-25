// While a test bounce is on its way, the checklist looks for it every 4 seconds.
{
  const waiting = setInterval(async () => {
    const now = document.getElementById('setup')
    if (!now.matches('[data-waiting]')) return clearInterval(waiting)
    const res = await fetch(location.pathname).catch(() => null) // the app is away: try again next time
    if (!res?.ok) return
    const next = new DOMParser().parseFromString(await res.text(), 'text/html').getElementById('setup')
    if (next && next.outerHTML !== now.outerHTML) now.replaceWith(next)
  }, 4000)
}
