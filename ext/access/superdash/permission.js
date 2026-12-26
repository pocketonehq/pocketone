// Says what the chosen permission allows.
{
  const scope = document.getElementById('scope'), help = document.getElementById('scope-help')
  const say = () => { help.textContent = scope.selectedOptions[0].dataset.about ?? '' }
  scope?.addEventListener('change', say)
  if (scope) say()
}
