// Usual types of file, added to the ones a file field takes.
for (const box of document.querySelectorAll('[data-add-to]')) {
  const input = document.getElementById(box.dataset.addTo)
  box.hidden = false
  box.addEventListener('click', (e) => {
    const add = e.target.closest('[data-lines]')?.dataset.lines.split(' ')
    if (!add) return
    input.value = [...new Set([...input.value.split('\n').map((s) => s.trim()).filter(Boolean), ...add])].join('\n')
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}
