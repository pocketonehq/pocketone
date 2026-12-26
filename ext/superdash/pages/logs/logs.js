// The logs page. In a block, so that its names stay out of the way of the page's other scripts.
{
  // Ticking entries in the list: all at once, or a range with Shift.
  const ticks = [...document.querySelectorAll('td.tick input')]
  const all = document.querySelector('[data-all]')
  const said = document.querySelector('[data-ticked]')
  let last = -1
  function count() {
    const n = ticks.filter((t) => t.checked).length
    all.checked = n === ticks.length
    said.textContent = n + ' selected'
  }
  if (all) {
    all.addEventListener('change', () => { for (const t of ticks) t.checked = all.checked; count() })
    ticks.forEach((tick, i) => tick.addEventListener('click', (e) => {
      if (e.shiftKey && last >= 0) for (const t of ticks.slice(Math.min(i, last), Math.max(i, last) + 1)) t.checked = tick.checked
      last = i
      count()
    }))
    addEventListener('pageshow', count) // going back restores the ticks
  }

  // Dragging across the chart opens the page with From and To set to what was selected. The two inputs do the same by
  // keyboard, and a click on a bar stays a link.
  const chart = document.querySelector('.chart svg')
  if (chart) {
    const bars = [...chart.querySelectorAll('[data-from]')], marked = bars.map((b) => b.classList.contains('in'))
    let first = -1, last = -1, x = 0, dragged = false
    const barAt = (at) => {
      const { left, width } = chart.getBoundingClientRect()
      return Math.min(bars.length - 1, Math.max(0, Math.floor(((at - left) / width) * bars.length)))
    }
    const ends = () => [Math.min(first, last), Math.max(first, last)]
    function markBars() {
      const [a, b] = ends()
      bars.forEach((bar, i) => bar.classList.toggle('in', dragged && first >= 0 ? i >= a && i <= b : marked[i]))
    }
    const stop = () => { first = -1; markBars() }

    const says = chart.parentNode.querySelector('figcaption span:nth-child(2)')
    says.textContent = says.textContent.replace('Click a bar', 'Click a bar or drag across several').replace('its time', 'their time')
    chart.style.touchAction = 'pan-y pinch-zoom' // a finger moving sideways selects; up and down still scrolls the page
    chart.style.userSelect = 'none'
    chart.addEventListener('dragstart', (e) => e.preventDefault()) // the bars are links
    chart.addEventListener('pointerdown', (e) => {
      if (!e.isPrimary || e.button !== 0) return
      dragged = false
      first = last = barAt(x = e.clientX)
    })
    addEventListener('pointermove', (e) => {
      if (first < 0 || !e.isPrimary || (!dragged && Math.abs(e.clientX - x) < 5)) return
      dragged = true
      last = barAt(e.clientX)
      markBars()
    })
    addEventListener('pointerup', (e) => {
      if (first < 0 || !e.isPrimary) return
      if (!dragged) return stop()
      const [a, b] = ends(), query = new URLSearchParams(location.search)
      query.set('from', bars[a].dataset.from)
      query.set('to', bars[b].dataset.to)
      query.delete('page')
      query.delete('until')
      first = -1 // the bars stay marked while the page loads
      location.search = query
    })
    addEventListener('pointercancel', stop) // the browser took the gesture to scroll
    addEventListener('keydown', (e) => { if (e.key === 'Escape' && first >= 0) stop() })
    addEventListener('pageshow', stop)
    // the end of a drag isn't a click on a bar; Enter on one has no detail
    chart.addEventListener('click', (e) => { if (dragged && e.detail) e.preventDefault() })
  }
}
