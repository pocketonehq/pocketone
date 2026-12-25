// Shows an accent color while it's being picked.
{
  document.getElementById('meta.accentColor').addEventListener('input', (e) => document.documentElement.style.setProperty('--accent', e.target.value))
}
