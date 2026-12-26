// <a data-panel>: the page it leads to opens in a panel over this one, so a list stays where it is. data-panel="wide" is
// for more than a form, and data-panel="small" is a box in the middle, for a question. The page is the same one, in a
// frame: with a click for a new tab, in a narrow window or without scripts, it opens as usual.
{
  const top = window.parent, framed = window !== top
  const at = (url) => url.pathname.replace(/\/$/, '')
  const link = (a) => new URL(a.href.baseVal ?? a.href, location) // one in an SVG has it elsewhere
  // a message for the page that comes next, when the one that had it was in the panel
  const later = sessionStorage.getItem('superdash.said')
  const say = (message) => {
    const p = document.createElement('p'), text = document.createElement('span')
    p.className = 'toast'
    p.setAttribute('role', 'status')
    text.textContent = message
    p.append(text)
    document.body.append(p)
  }
  if (later && !framed) {
    sessionStorage.removeItem('superdash.said')
    say(later)
  }

  if (framed) {
    addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !e.defaultPrevented && !document.querySelector('details.menu[open],dialog[open]')) frameElement.dispatchEvent(new CustomEvent('leave'))
    })
    // what isn't part of the page in the panel opens in the whole window
    const start = frameElement.dataset.start
    addEventListener('click', (e) => {
      const a = e.target.closest?.('a[href]')
      if (!a || e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || a.hasAttribute('download')) return
      const url = link(a), to = at(url)
      if ((a.target.baseVal ?? a.target) || url.origin !== location.origin) return
      // Cancel goes back to a page that's in the panel too, and otherwise closes it
      if (a.matches('[data-back]') && !(at(location) !== start && (to === start || to.startsWith(start + '/')))) return e.preventDefault(), frameElement.dispatchEvent(new CustomEvent('leave'))
      if (url.hash && to === at(location)) return
      if (to === start || to.startsWith(start + '/') || at(location).startsWith(to + '/') && to.startsWith(start)) return
      e.preventDefault()
      frameElement.dispatchEvent(new CustomEvent('leave', { detail: url.href }))
    })
  } else {
    const open = (a) => {
      const box = document.createElement('dialog'), frame = document.createElement('iframe'), bar = document.createElement('div')
      const size = a.dataset.panel || 'form', url = link(a), start = at(url)
      box.className = 'panel ' + size
      bar.className = 'panel-bar'
      const button = (icon, title, act) => {
        const b = document.createElement(act ? 'button' : 'a')
        b.className = 'button icon-only'
        b.title = title
        b.setAttribute('aria-label', title)
        b.append(uiIcon(icon))
        if (act) b.type = 'button', b.addEventListener('click', act)
        else b.href = url.href
        bar.append(b)
      }
      let loads = 0
      // changes that aren't saved: the page in the frame knows
      const stay = () => { try { return frame.contentWindow.unsavedChanges?.() && !confirm("Leave without saving? Your changes won't be kept.") } catch { return false } }
      const close = (to, said) => {
        try { frame.contentWindow.savedChanges?.() } catch {}
        if (!to && window.unsavedChanges?.()) { // a reload would lose what's typed here
          box.close()
          if (said) say(said)
          return
        }
        if (said) sessionStorage.setItem('superdash.said', said)
        if (to) location.assign(to)
        else if (loads > 1) location.reload() // something was sent there, so this page may be old
        else box.close()
      }
      const leave = (to) => { if (!stay()) close(to) }
      if (size !== 'small') button('maximize-2', 'Open as a page')
      button('x', 'Close', () => leave())
      frame.title = a.textContent.trim() || a.getAttribute('title')
      frame.dataset.start = start
      frame.addEventListener('leave', (e) => leave(e.detail))
      frame.addEventListener('load', () => {
        let page
        try { page = frame.contentWindow.location } catch { return location.assign(url.href) }
        if (page.href === 'about:blank') return
        loads++
        const now = at(page), said = frame.contentDocument.querySelector('.toast')?.textContent.trim()
        if (now === '/_/login') return location.assign(url.href)
        // it went on to another page: that one was done there
        if (now !== start && !now.startsWith(start + '/')) return close(now === at(location) ? '' : page.href, said)
        if (size === 'small') {
          const main = frame.contentDocument.querySelector('main')
          frame.style.height = Math.min(main.getBoundingClientRect().height, innerHeight * 0.8) + 'px'
        }
        box.dataset.ready = ''
        frame.contentWindow.focus()
        frame.contentDocument.querySelector('[autofocus]')?.focus()
      })
      box.addEventListener('cancel', (e) => { e.preventDefault(); leave() })
      box.addEventListener('mousedown', (e) => { if (e.target === box) leave() }) // beside the panel
      box.addEventListener('close', () => { box.remove(); (a.closest('details.menu')?.querySelector('summary') ?? a).focus() })
      frame.src = url.href
      box.append(bar, frame)
      document.body.append(box)
      box.showModal()
    }
    addEventListener('click', (e) => {
      const a = e.target.closest?.('a[data-panel]')
      if (!a || e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || innerWidth < 760) return
      e.preventDefault()
      a.closest('details.menu')?.removeAttribute('open')
      open(a)
    })
  }

  // A click anywhere on a table's row is one on its first link.
  addEventListener('click', (e) => {
    const row = e.target.closest?.('tbody tr')
    if (!row || e.defaultPrevented || e.button || getSelection().toString() || e.target.closest('a,button,input,select,textarea,label,summary,details,form.row,.tick,.end')) return
    const a = row.querySelector(':scope>:first-child>a,:scope>.tick+*>a')
    a?.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, metaKey: e.metaKey, ctrlKey: e.ctrlKey, shiftKey: e.shiftKey }))
  })
}

// "Go to": every page and collection by name, with Cmd or Ctrl and K.
{
  const box = document.querySelector('.finder'), button = document.querySelector('[data-finder]')
  if (box && button && window === parent) {
    const input = box.querySelector('input'), list = box.querySelector('ul'), none = box.querySelector('p')
    const mac = /Mac|iP/.test(navigator.platform)
    button.hidden = false
    button.querySelector('kbd').textContent = mac ? '⌘K' : 'Ctrl K'
    let asked = false
    const shown = () => [...list.children].filter((li) => !li.hidden)
    const pick = (li) => {
      for (const x of list.children) x.classList.toggle('on', x === li)
      li?.scrollIntoView({ block: 'nearest' })
    }
    const find = () => {
      const words = input.value.toLowerCase().split(/\s+/).filter(Boolean)
      for (const li of list.children) li.hidden = !words.every((w) => li.textContent.toLowerCase().includes(w)) || (!words.length && li.dataset.system !== undefined)
      none.hidden = shown().length > 0
      pick(shown()[0])
    }
    const open = async () => {
      if (box.open) return
      document.getElementById('side').hidePopover?.()
      box.showModal()
      input.value = ''
      find()
      if (asked || !box.dataset.collections) return
      asked = true
      const res = await fetch(box.dataset.collections).catch(() => {})
      if (!res?.ok) return
      for (const name of await res.json()) {
        const li = document.createElement('li'), a = document.createElement('a'), text = document.createElement('span'), kind = document.createElement('small')
        if (name.startsWith('_')) li.dataset.system = ''
        a.href = '/_/collections/' + encodeURIComponent(name)
        text.textContent = name
        kind.textContent = 'Collection'
        a.append(uiIcon('table-2'), text, kind)
        li.append(a)
        list.append(li)
      }
      find()
    }
    button.addEventListener('click', open)
    addEventListener('keydown', (e) => {
      if (e.key.toLowerCase() !== 'k' || !(mac ? e.metaKey : e.ctrlKey) || e.shiftKey || e.altKey) return
      e.preventDefault()
      if (!document.querySelector('dialog[open]')) open()
    })
    input.addEventListener('input', find)
    box.addEventListener('keydown', (e) => {
      const all = shown(), i = all.findIndex((li) => li.classList.contains('on'))
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') pick(all[(i + (e.key === 'ArrowDown' ? 1 : all.length - 1)) % all.length])
      else if (e.key === 'Enter' && e.target === input) all[i]?.querySelector('a').click()
      else return
      e.preventDefault()
    })
    box.addEventListener('mousedown', (e) => { if (e.target === box) box.close() })
  }
}
