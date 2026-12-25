// Adds and removes rate limit rules without sending the form, and fills in the addresses and headers the page suggests.
const form = document.querySelector('.requests')
const rows = form.querySelector('.rules tbody')
const on = document.getElementById('rateLimits.enabled')
const changed = () => form.dispatchEvent(new Event('input')) // so leaving the page asks first

form.addEventListener('click', (e) => {
  const button = e.target.closest('button')
  if (!button) return
  if (button.name === 'action') {
    e.preventDefault()
    rows.append(document.getElementById('new-rule').content.cloneNode(true))
    if (rows.children.length === 1) on.checked = true
    rows.lastElementChild.querySelector('input').focus()
    changed()
  } else if (button.name === 'remove') {
    e.preventDefault()
    button.closest('tr').remove()
    if (!rows.children.length) on.checked = false
    changed()
  } else if (button.dataset.line) {
    const { line, fill, add } = button.dataset, box = document.getElementById(fill ?? add)
    const lines = fill ? [] : box.value.split('\n').filter((l) => l.trim())
    if (!lines.includes(line)) lines.push(line)
    box.value = lines.join('\n')
    changed()
  }
})
for (const bar of form.querySelectorAll('[data-needs-js]')) bar.hidden = false
