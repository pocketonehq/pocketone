// Zooming, moving by dragging, and highlighting what a collection relates to. Without this, the diagram scrolls.
{
  const box = document.querySelector('.diagram'), svg = box.querySelector('svg')
  const { width, height } = svg.viewBox.baseVal
  let scale = 0.8

  /** Zooms, keeping the point of the diagram at x, y of the box where it is. */
  function zoom(to, x = box.clientWidth / 2, y = box.clientHeight / 2) {
    to = Math.min(2, Math.max(0.1, to))
    const left = ((box.scrollLeft + x) / scale) * to - x, top = ((box.scrollTop + y) / scale) * to - y
    scale = to
    svg.setAttribute('width', width * scale)
    svg.setAttribute('height', height * scale)
    box.scrollTo(left, top)
  }
  for (const b of document.querySelectorAll('[data-zoom]')) {
    b.hidden = false
    b.addEventListener('click', () => zoom(b.dataset.zoom === 'fit' ? Math.min(1, box.clientWidth / width, box.clientHeight / height) : scale * b.dataset.zoom))
  }
  box.addEventListener('wheel', (e) => { // a pinch on a trackpad comes as this too
    if (!e.ctrlKey && !e.metaKey) return
    e.preventDefault()
    const at = box.getBoundingClientRect()
    zoom(scale * Math.exp(-e.deltaY * 0.005), e.clientX - at.left, e.clientY - at.top)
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
