// A map to pick a geoPoint field's place on. The longitude and latitude stay the form's inputs, and the map follows them.
// Leaflet is loaded when a map is first opened, and nothing is asked of OpenStreetMap before that.
{
  const files = document.currentScript.dataset
  const element = (name, props, ...children) => {
    const el = Object.assign(document.createElement(name), props)
    el.append(...children)
    return el
  }

  let loading
  function load() {
    const loaded = (el) => new Promise((done, failed) => {
      el.addEventListener('load', done)
      el.addEventListener('error', () => { el.remove(); failed(new Error('not loaded')) })
      document.head.append(el) // before map.css, which changes some of it
    })
    return loading ??= Promise.all([loaded(element('link', { rel: 'stylesheet', href: files.css })), loaded(element('script', { src: files.js }))])
      .catch((e) => { loading = undefined; throw e })
  }

  function pinMap(button) {
    const group = button.closest('fieldset'), [lon, lat] = group.querySelectorAll('input[type=number]')
    const name = group.querySelector('legend').textContent.trim()
    const text = element('input', { type: 'search', placeholder: 'Search for an address', ariaLabel: `Search for an address for ${name}`, autocomplete: 'off' })
    const go = element('button', { type: 'button', textContent: 'Search' })
    const status = element('p', { className: 'muted help', role: 'status' })
    const places = element('ul', { className: 'places' })
    const box = element('div', { className: 'map' })
    const panel = element('div', { className: 'map-panel', role: 'group', ariaLabel: `Map for ${name}`, hidden: true },
      element('div', { className: 'bar' }, text, go), status, places, box,
      element('p', { className: 'muted help', textContent: 'Drag the pin, or click the map to put it there. With the keyboard, tab to the pin and use the arrow keys, with Shift for bigger steps.' }))
    let map, pin, timer

    const within = (n, most) => Math.min(most, Math.max(-most, n))
    const point = () => [within(+lat.value, 90), within(+lon.value, 180)]
    const inView = () => map.panInside(pin.getLatLng(), { padding: [30, 50], animate: false })
    function follow() {
      clearTimeout(timer)
      if (!map || panel.hidden) return
      pin.setLatLng(point())
      inView()
    }

    // The inputs' events make this count as typing: for drafts, unsaved changes and the link to OpenStreetMap.
    function put(to) {
      const { lat: y, lng: x } = L.latLng(to).wrap()
      lat.value = +within(y, 90).toFixed(6)
      lon.value = +within(x, 180).toFixed(6)
      pin.setLatLng(point())
      for (const input of [lon, lat]) input.dispatchEvent(new Event('input', { bubbles: true }))
    }

    function draw() {
      const move = !matchMedia('(prefers-reduced-motion: reduce)').matches
      const at = point()
      map = L.map(box, { worldCopyJump: true, doubleClickZoom: false, zoomAnimation: move, fadeAnimation: move, markerZoomAnimation: move, inertia: move })
      map.attributionControl.setPrefix(false)
      map.setView(at, at[0] || at[1] ? 13 : 2) // 0, 0 is a field nobody has filled in
      L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
        minZoom: 2, maxZoom: 19,
        referrerPolicy: 'origin', // their rules ask for a Referer: the app's address, not the page's
        attribution: '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener noreferrer">OpenStreetMap</a> contributors',
      }).addTo(map)
      pin = L.marker(at, {
        draggable: true, autoPan: true, alt: `Pin for ${name}`,
        icon: L.icon({ iconUrl: files.icon, iconRetinaUrl: files.icon2x, shadowUrl: files.shadow, iconSize: [25, 41], iconAnchor: [12, 41], shadowSize: [41, 41] }),
      }).addTo(map)
      pin.on('dragend', () => put(pin.getLatLng()))
      map.on('click', (e) => put(e.latlng))
      pin.getElement().addEventListener('keydown', (e) => {
        const way = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key]
        if (!way || e.altKey || e.ctrlKey || e.metaKey) return
        e.preventDefault()
        put(map.unproject(map.project(pin.getLatLng()).add(L.point(way).multiplyBy(e.shiftKey ? 80 : 8))))
        inView()
      })
    }

    // Only when asked: their rules don't allow searching while someone types.
    let asked = '', busy = false
    async function search() {
      const q = text.value.trim()
      if (busy || !q || q === asked) return
      busy = true
      asked = q
      places.replaceChildren()
      status.textContent = 'Searching…'
      try {
        const res = await fetch('https://nominatim.openstreetmap.org/search?' + new URLSearchParams({ format: 'jsonv2', limit: 6, q }),
          { referrerPolicy: 'origin', signal: AbortSignal.timeout(15000) })
        if (!res.ok) throw new Error(res.status)
        const found = await res.json()
        places.append(...found.map((place) => {
          const pick = element('button', { type: 'button', textContent: place.display_name })
          pick.addEventListener('click', () => {
            const [south, north, west, east] = place.boundingbox
            put([+place.lat, +place.lon])
            map.fitBounds([[+south, +west], [+north, +east]], { maxZoom: 16, animate: false })
            inView()
            places.replaceChildren()
            asked = ''
            status.textContent = `The pin is at ${place.display_name}.`
            pin.getElement().focus()
          })
          return element('li', {}, pick)
        }))
        status.textContent = found.length ? 'Choose a place:' : `Nothing found for "${q}".`
      } catch {
        asked = ''
        status.textContent = "The address search didn't answer. Try again."
      }
      busy = false
    }
    go.addEventListener('click', search)
    text.addEventListener('keydown', (e) => {
      if (e.key !== 'Enter' || e.isComposing) return
      e.preventDefault() // it would save the record
      search()
    })
    panel.addEventListener('input', (e) => e.stopPropagation()) // what's searched for isn't a change to the record

    for (const input of [lon, lat]) {
      input.addEventListener('input', () => { // also from a restored draft
        clearTimeout(timer)
        timer = setTimeout(follow, 300)
      })
    }
    button.addEventListener('click', async () => {
      const show = panel.hidden
      panel.hidden = !show
      button.ariaExpanded = String(show)
      button.textContent = show ? 'Hide the map' : 'Show the map'
      if (!show) return
      if (map) {
        map.invalidateSize({ animate: false })
        return follow()
      }
      status.textContent = 'Loading the map…'
      try {
        await load()
      } catch {
        status.textContent = "The map didn't load. Hide it and show it to try again."
        return
      }
      status.textContent = ''
      if (!map && !panel.hidden) draw() // it may have been hidden, or hidden and shown, meanwhile
    })
    button.parentElement.after(panel)
    button.hidden = false
  }

  // The inputs of a locked record are disabled, and so would its map be.
  for (const button of document.querySelectorAll('[data-pin-map]:not(:disabled)')) pinMap(button)
}
