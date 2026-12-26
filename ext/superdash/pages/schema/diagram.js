// Zooming, moving by dragging, and highlighting what a collection relates to. Without this, the diagram scrolls.
{
  const box = document.querySelector('.diagram'), svg = box.querySelector('svg')
  const { width, height } = svg.viewBox.baseVal
  let scale = 0.8

  /** Zooms, keeping the point of the diagram at x, y of the window where it is. */
  function zoom(to, x, y) {
    const view = box.getBoundingClientRect(), was = svg.getBoundingClientRect(), old = scale
    x ??= view.left + view.width / 2
    y ??= view.top + view.height / 2
    scale = Math.min(2, Math.max(0.1, to))
    svg.setAttribute('width', width * scale)
    svg.setAttribute('height', height * scale)
    const now = svg.getBoundingClientRect(), by = scale / old
    box.scrollBy(now.left + (x - was.left) * by - x, now.top + (y - was.top) * by - y)
  }
  // all of it, below the buttons over it
  const { paddingTop, paddingBottom } = getComputedStyle(box)
  const whole = () => Math.min(1, box.clientWidth / width, (box.clientHeight - parseFloat(paddingTop) - parseFloat(paddingBottom)) / height)
  zoom(Math.max(0.6, whole())) // smaller can't be read
  box.scrollTo(0, 0)
  for (const b of document.querySelectorAll('[data-zoom]')) {
    b.hidden = false
    b.addEventListener('click', () => zoom(b.dataset.zoom === 'fit' ? whole() : scale * b.dataset.zoom))
  }
  box.addEventListener('wheel', (e) => { // a pinch on a trackpad comes as this too
    if (!e.ctrlKey && !e.metaKey) return
    e.preventDefault()
    zoom(scale * Math.exp(-e.deltaY * 0.005), e.clientX, e.clientY)
  }, { passive: false })

  let from, dragged = false
  box.addEventListener('pointerdown', (e) => {
    dragged = false
    if (e.pointerType === 'mouse' && e.button === 0) from = { x: e.clientX, y: e.clientY, left: box.scrollLeft, top: box.scrollTop }
  })
  addEventListener('pointermove', (e) => {
    if (!from) return
    const x = e.clientX - from.x, y = e.clientY - from.y
    if (!dragged && Math.hypot(x, y) < 5) return
    dragged = true
    box.classList.add('moving')
    box.scrollTo(from.left - x, from.top - y)
  })
  addEventListener('pointerup', () => {
    from = undefined
    box.classList.remove('moving')
  })
  box.addEventListener('dragstart', (e) => e.preventDefault())
  box.addEventListener('click', (e) => { if (dragged) e.preventDefault() }) // the end of a drag isn't a click on a link

  let over = null
  function look(table) {
    if (table === over) return
    over = table
    const id = table?.dataset.id, ids = new Set([id])
    svg.classList.toggle('focused', !!table)
    for (const line of svg.querySelectorAll('.lines path')) {
      const { from, to } = line.dataset, on = from === id || to === id
      line.classList.toggle('near', on)
      if (on) ids.add(from).add(to)
    }
    for (const t of svg.querySelectorAll('.table')) t.classList.toggle('near', !!table && ids.has(t.dataset.id))
  }
  for (const event of ['pointerover', 'focusin']) box.addEventListener(event, (e) => look(e.target.closest('.table')))
  for (const event of ['pointerleave', 'focusout']) box.addEventListener(event, () => look(null))
}
