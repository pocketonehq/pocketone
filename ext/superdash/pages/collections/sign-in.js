// Turning on a method that needs something first, such as OAuth2 without a provider, goes to that. Adding it turns the method on.
for (const box of document.querySelectorAll('input[data-first]')) {
  box.addEventListener('click', (e) => {
    if (!box.checked) return
    e.preventDefault()
    document.getElementById(box.dataset.first).click()
  })
}
