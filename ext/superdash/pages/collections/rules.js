// A closed rule says what's typed in it. Clicking "When this is true" goes to where the rule is written.
for (const code of document.querySelectorAll('[data-rule-of]')) {
  const input = document.getElementById(code.dataset.ruleOf)
  input.addEventListener('input', () => { code.textContent = input.value })
  code.closest('details').addEventListener('click', (e) => { if (e.detail && e.target.value === 'some') input.focus() }) // not with the arrow keys
}
