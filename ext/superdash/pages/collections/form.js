// What a record's form does beyond the browser's own inputs. It saves without this.
{
  const form = document.querySelector('main form[data-unsaved]')
  const say = (input) => {
    const p = document.createElement('p')
    p.className = 'wrong'
    p.role = 'status'
    input.after(p)
    return p
  }

  for (const input of document.querySelectorAll('textarea[data-json]')) {
    const problem = say(input)
    input.addEventListener('input', () => {
      problem.textContent = ''
      try {
        if (input.value.trim()) JSON.parse(input.value)
      } catch (e) {
        problem.textContent = `This isn't valid JSON yet: ${e.message}`
      }
    })
  }

  for (const a of document.querySelectorAll('a[data-map]')) {
    const [lon, lat] = a.closest('fieldset').querySelectorAll('input[type=number]')
    const update = () => { a.href = `https://www.openstreetmap.org/?mlat=${+lat.value}&mlon=${+lon.value}#map=14/${+lat.value}/${+lon.value}` }
    lon.addEventListener('input', update)
    lat.addEventListener('input', update)
  }

  const make = document.querySelector('[data-make-password]')
  if (make) {
    make.hidden = false
    make.addEventListener('click', async () => {
      const letters = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789-_.!+*@' // 64, so every byte is as likely
      const made = [...crypto.getRandomValues(new Uint8Array(20))].map((n) => letters[n % 64]).join('')
      for (const input of [document.getElementById('field.password'), document.getElementById('passwordConfirm')]) {
        input.value = made
        input.dispatchEvent(new Event('input', { bubbles: true }))
      }
      await navigator.clipboard.writeText(made)
      make.textContent = 'Filled in and copied. Make another'
    })
  }

  // The files to add: picking more keeps the ones picked before, and each can be taken off again.
  for (const input of document.querySelectorAll('input[type=file][data-files]')) {
    const list = document.createElement('ul')
    let picked = []
    list.className = 'files'
    list.ariaLabel = 'Files to add'
    input.after(list)
    function draw() {
      const all = new DataTransfer()
      for (const file of picked) all.items.add(file)
      input.files = all.files
      list.replaceChildren(...picked.map((file) => {
        const li = document.createElement('li'), remove = document.createElement('button'), name = document.createElement('span')
        name.textContent = `${file.name} (${file.size < 1e6 ? Math.ceil(file.size / 1e3) + ' KB' : (file.size / 1e6).toFixed(1) + ' MB'})`
        remove.type = 'button'
        remove.textContent = 'Remove'
        remove.ariaLabel = `Remove ${file.name}`
        remove.addEventListener('click', () => { picked = picked.filter((f) => f !== file); draw() })
        if (/^image\/(png|jpeg|gif|webp)$/.test(file.type) && file.size < 5e6) {
          const img = document.createElement('img'), reader = new FileReader()
          img.alt = ''
          reader.addEventListener('load', () => { img.src = reader.result })
          reader.readAsDataURL(file)
          li.append(img)
        }
        li.append(name, remove)
        return li
      }))
    }
    input.addEventListener('change', () => {
      const added = [...input.files]
      if (input.multiple) picked.push(...added.filter((f) => !picked.some((p) => p.name === f.name && p.size === f.size && p.lastModified === f.lastModified)))
      else if (added.length) picked = added
      draw()
    })
  }

  // A change that's asked about: the browser wants its box ticked before it sends the form, so picked files and a typed
  // password stay.
  for (const box of document.querySelectorAll('[data-by-hand]')) {
    const [change, sure] = box.querySelectorAll('input')
    const update = () => {
      sure.required = change.checked !== (box.dataset.byHand === 'on')
      if (!sure.required) sure.checked = false
    }
    form.addEventListener('change', update)
    update()
  }

  // What's typed is kept in this browser until it's saved, for a page that's closed or signed out before that. Passwords and
  // files aren't.
  if (form?.dataset.draft && !form.querySelector('fieldset:disabled')) {
    const key = 'superdash_draft_' + form.dataset.draft
    const said = document.querySelector('main > .done')?.textContent
    if (said === 'Saved.') localStorage.removeItem(key)
    if (said === 'Added.') localStorage.removeItem(key.replace(/\/.*/, '/')) // of the page it was added on

    const inputs = () => [...form.elements].filter((el) => el.name && !el.closest('.sure') && !['hidden', 'password', 'file', 'submit'].includes(el.type) && el.localName !== 'fieldset')
    const ticks = (el) => el.type === 'checkbox' || el.type === 'radio'
    const read = () => JSON.stringify(inputs().filter((el) => !ticks(el) || el.checked).map((el) =>
      [el.name, el.value, ...(ticks(el) && el.closest('[data-chosen]') ? [el.type, el.closest('label').querySelector('span')?.textContent.trim() ?? ''] : [])]))

    function write(values) {
      for (const el of inputs()) if (ticks(el)) el.checked = false
      for (const [name, value, type, text] of values) {
        const same = inputs().filter((el) => el.name === name)
        let el = same.find((el) => !ticks(el) || el.value === value)
        const box = type && [...form.querySelectorAll('[data-chosen]')].find((b) => b.dataset.chosen === name)
        if (!el && box) { // a relation picked with the search
          const label = document.createElement('label'), span = document.createElement('span')
          el = document.createElement('input')
          Object.assign(el, { type, name, value })
          span.textContent = text
          label.className = 'check'
          label.append(el, ' ', span)
        }
        if (!el) continue // a field or a choice that's gone
        if (ticks(el)) el.checked = true
        else el.value = value
        if (box) box.append(el.closest('label'))
        el.dispatchEvent(new Event('change', { bubbles: true }))
        el.dispatchEvent(new Event('input', { bubbles: true }))
      }
    }

    const start = read(), draft = localStorage.getItem(key)
    if (draft && draft !== start) {
      const p = document.createElement('p')
      p.className = 'done bar'
      p.role = 'status'
      p.append("Changes you didn't save are still in this browser. ")
      for (const [text, click] of [['Restore them', () => write(JSON.parse(draft))], ['Discard them', () => localStorage.removeItem(key)]]) {
        const b = document.createElement('button')
        b.type = 'button'
        b.textContent = text
        b.addEventListener('click', () => { click(); p.remove() })
        p.append(b)
      }
      form.before(p)
    }
    let timer
    form.addEventListener('input', () => {
      clearTimeout(timer)
      timer = setTimeout(() => {
        const now = read()
        try {
          if (now === start) localStorage.removeItem(key)
          else localStorage.setItem(key, now)
        } catch {
          localStorage.removeItem(key) // more than a browser keeps
        }
      }, 400)
    })
  }
}
