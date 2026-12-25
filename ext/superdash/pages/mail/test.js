// Remembers the last address, as PocketBase's dashboard does.
{
  const key = 'pbLastTestEmail'
  const to = document.getElementById('email')
  to.value = localStorage.getItem(key) || to.value
  to.form.addEventListener('submit', () => localStorage.setItem(key, to.value))
}
