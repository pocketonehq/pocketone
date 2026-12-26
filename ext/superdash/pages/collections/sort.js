// data-sort="<what a row is>": its rows are put in order by dragging, or with a button for the keyboard.
{
  for (const box of document.querySelectorAll('[data-sort]')) {
    const what = box.dataset.sort
    let dragged, was
    const moved = () => { box.dispatchEvent(new Event('input', { bubbles: true })); label() }
    // the first can't go up, and rows come and go
    function label() {
      for (const row of box.children) {
        let up = row.querySelector('.up')
        if (!up) {
          up = document.createElement('button')
          up.type = 'button'
          up.className = 'up'
          up.textContent = '↑'
          up.title = 'Move up, or drag the row'
          up.addEventListener('click', (e) => {
            e.preventDefault() // in a label, it isn't a tick
            row.previousElementSibling?.before(row)
            moved()
            up.focus()
          })
          if (row.matches('tr')) row.cells[row.cells.length - 1].prepend(up)
          else row.append(up)
          row.draggable = true
        }
        up.disabled = row === box.firstElementChild
        up.ariaLabel = `Move ${what} ${row.querySelector('a,span')?.textContent.trim() ?? ''} up`
      }
    }
    const rowOf = (e) => [...box.children].find((row) => row.contains(e.target))
    box.addEventListener('dragstart', (e) => {
      dragged = rowOf(e)
      was = dragged.nextElementSibling
      e.dataTransfer.effectAllowed = 'move'
      e.dataTransfer.setData('text/plain', '') // Firefox drags nothing without data
    })
    box.addEventListener('dragover', (e) => {
      if (!dragged) return // something from outside, such as a file
      e.preventDefault()
      const over = rowOf(e)
      if (!over || over === dragged) return
      if (dragged.compareDocumentPosition(over) & Node.DOCUMENT_POSITION_FOLLOWING) over.after(dragged)
      else over.before(dragged)
    })
    box.addEventListener('drop', (e) => { if (dragged) e.preventDefault() })
    box.addEventListener('dragend', () => {
      if (dragged.nextElementSibling !== was) moved()
      dragged = undefined
    })
    new MutationObserver(() => { if (!dragged) label() }).observe(box, { childList: true })
    label()
  }

  // the order of a collection's fields is saved with a form that shows up once it's changed
  const save = document.querySelector('[data-save-order]')
  if (save) document.querySelector('tbody[data-sort]').addEventListener('input', () => { save.hidden = false })
}
