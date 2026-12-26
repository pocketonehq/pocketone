// The form without this lists every scope, and the app refuses one the owner can't hold. This shows only those the
// owner's collection can.
{
  const form = document.querySelector('.new-token')
  const { ownerCollection, owner } = form.elements

  const update = () => {
    const superuser = ownerCollection.value === '_superusers'
    owner.required = !superuser
    if (owner.required) owner.closest('details').open = true // the browser asks for it, so it has to be seen
    owner.placeholder = superuser ? 'You' : 'Email or id'
    let chosen = 0
    for (const row of form.querySelectorAll('.scope')) {
      const level = row.querySelector('select')
      const options = [...level.options].slice(1)
      for (const o of options) o.hidden = o.disabled = !!o.dataset.held && !o.dataset.held.split(' ').includes(ownerCollection.value)
      if (level.selectedIndex > 0 && level.options[level.selectedIndex].disabled) level.value = ''
      row.hidden = options.every((o) => o.disabled)
      if (level.value) chosen++
    }
    for (const group of form.querySelectorAll('.scopes section')) group.hidden = !group.querySelector('.scope:not([hidden])')
    form.querySelector('[data-chosen]').textContent = form.elements.full.value ? '' : `${chosen || 'Nothing'} chosen`
  }
  form.addEventListener('change', update)
  update()
}
