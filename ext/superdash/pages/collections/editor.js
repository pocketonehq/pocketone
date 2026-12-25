// Rich text for <textarea data-html>, which stays the form's input: it's changed only when something is changed here, and
// whatever HTML this has no button for is kept. The text is in a frame that runs nothing and sends nothing, since HTML
// saved by someone else could otherwise add inputs and buttons to this page.
{
  const tags = (html) => {
    const n = {}
    for (const [, name] of html.replace(/<!--[\s\S]*?-->/g, '').matchAll(/<([a-z][\w:-]*)/gi)) n[name.toLowerCase()] = (n[name.toLowerCase()] ?? 0) + 1
    return n
  }
  /** Whether a browser leaves out some of the HTML when it reads it, such as a <tr> without its table. */
  function loses(from, to) {
    const a = tags(from), b = tags(to)
    return Object.keys(a).some((name) => a[name] > (b[name] ?? 0))
  }

  // What's pasted keeps its structure, and not the look of where it came from.
  const pasted = 'p,br,hr,a,b,strong,i,em,u,s,del,q,sup,sub,h1,h2,h3,h4,h5,h6,ul,ol,li,blockquote,pre,code,img,table,thead,tbody,tfoot,tr,td,th'
  const attributes = ['href', 'src', 'alt', 'title', 'colspan', 'rowspan', 'width', 'height']
  function cleaned(html) {
    const { body } = new DOMParser().parseFromString(html, 'text/html')
    for (const el of body.querySelectorAll('script,style,meta,link,title,template')) el.remove()
    for (const el of [...body.querySelectorAll('*')]) {
      if (!el.matches(pasted)) el.replaceWith(...el.childNodes)
      else for (const { name, value } of [...el.attributes]) if (!attributes.includes(name) || /^\s*(javascript|vbscript|file):/i.test(value)) el.removeAttribute(name)
    }
    return body.innerHTML
  }

  function edit(source) {
    const still = source.readOnly || source.matches(':disabled'), required = source.required, name = source.labels[0]?.textContent.trim() ?? source.ariaLabel
    const bar = document.createElement('div'), frame = document.createElement('iframe'), note = document.createElement('p')
    let doc, body, timer, visual = false
    let start = '', from = '' // the frame's HTML before anything was changed, and the input's it was made of
    bar.className = 'rich-bar'
    bar.role = 'group'
    bar.ariaLabel = `Editing ${name}`
    frame.className = 'rich'
    frame.title = name
    frame.setAttribute('sandbox', 'allow-same-origin')
    note.className = 'help'
    note.role = 'status'

    function save() {
      clearTimeout(timer)
      if (!visual || still || body.innerHTML === start) return false
      start = body.innerHTML
      from = /^(<(p|div|h[1-6]|blockquote|pre)>)?(<br>)?(<\/(p|div|h[1-6]|blockquote|pre)>)?$/.test(start) ? '' : start // an empty line is what's left of nothing
      source.value = from
      return true
    }
    const changed = () => { if (save()) source.dispatchEvent(new Event('input', { bubbles: true })) }
    function run(command, value) {
      frame.contentWindow.focus()
      body.focus()
      doc.execCommand(command, false, value)
      changed()
      state()
    }

    const tools = [] // disabled while the HTML is shown
    // a button of the toolbar: an icon, named for screen readers and in its tooltip
    function button(text, icon, click) {
      const b = document.createElement('button')
      b.type = 'button'
      if (document.getElementById('i-' + icon)) { // the page drew it (ui.icons)
        b.append(uiIcon(icon))
        b.title = b.ariaLabel = text
      } else b.textContent = text
      b.addEventListener('mousedown', (e) => e.preventDefault()) // the text keeps its selection
      b.addEventListener('click', click)
      bar.append(b)
      return b
    }
    const toggles = {}
    const blocks = document.createElement('select')
    if (!still) {
      blocks.ariaLabel = 'Style'
      for (const [tag, label] of [['p', 'Paragraph'], ['h1', 'Heading 1'], ['h2', 'Heading 2'], ['h3', 'Heading 3'], ['h4', 'Heading 4'], ['blockquote', 'Quote'], ['pre', 'Code']]) blocks.append(new Option(label, tag))
      blocks.addEventListener('input', (e) => e.stopPropagation()) // it isn't one of the form's
      blocks.addEventListener('change', (e) => { e.stopPropagation(); run('formatBlock', `<${blocks.value}>`) })
      bar.append(blocks)
      for (const [command, label, icon] of [['bold', 'Bold', 'bold'], ['italic', 'Italic', 'italic'], ['insertUnorderedList', 'Bullets', 'list'], ['insertOrderedList', 'Numbers', 'list-ordered']]) toggles[command] = button(label, icon, () => run(command))
      tools.push(blocks, ...Object.values(toggles), button('Link', 'link', link), button('Image', 'image', () => pick(source, image)))
    }
    const html = button('HTML', 'code-xml', () => { save(); show(!visual) })
    html.classList.add('last')

    function state() {
      for (const [command, b] of Object.entries(toggles)) b.ariaPressed = doc.queryCommandState(command)
      const at = doc.queryCommandValue('formatBlock')
      blocks.value = [...blocks.options].some((o) => o.value === at) ? at : 'p'
    }

    // An address of the app is kept without the app's own part, when the field is set to.
    const own = (url) => (source.dataset.html === 'own' && url.startsWith(location.origin + '/') ? url.slice(location.origin.length) : url)
    function link() {
      const at = doc.getSelection().anchorNode, a = (at?.nodeType === 1 ? at : at?.parentElement)?.closest('a')
      const to = prompt('The address to link to. Leave it empty to remove the link.', a?.getAttribute('href') ?? 'https://')?.trim()
      if (to === undefined || (!a && (!to || to === 'https://'))) return
      if (/^(javascript|vbscript|data):/i.test(to)) return alert("A link can't run code.")
      if (a) {
        if (to) a.setAttribute('href', own(to))
        else a.replaceWith(...a.childNodes)
        return changed()
      }
      if (!doc.getSelection().isCollapsed) return run('createLink', own(to))
      const added = doc.createElement('a')
      added.setAttribute('href', own(to))
      added.textContent = to
      run('insertHTML', added.outerHTML)
    }
    function image(path) {
      const img = doc.createElement('img')
      img.setAttribute('src', own(location.origin + path))
      img.alt = ''
      run('insertHTML', img.outerHTML)
    }

    function show(on) {
      note.textContent = ''
      if (on) {
        from = source.value
        body.innerHTML = from
        start = body.innerHTML
        if (loses(from, start)) {
          on = false
          note.textContent = 'This HTML has parts that would be lost in the editor, so it can only be changed as HTML.'
        } else if ([...body.querySelectorAll('img[src]')].some((img) => !/^data:/.test(img.src) && new URL(img.src, location).origin !== location.origin)) {
          note.textContent = "Pictures from other sites aren't shown here. They're kept."
        }
      }
      visual = on
      frame.hidden = !on
      source.hidden = on
      source.required = required && !on // the browser can't point at an input that isn't shown; PocketBase checks it
      html.ariaPressed = !on
      for (const tool of tools) tool.disabled = !on
      if (on && !still) state()
    }

    frame.addEventListener('load', () => {
      doc = frame.contentDocument
      body = doc.body
      const css = doc.createElement('link')
      css.rel = 'stylesheet'
      css.href = new URL(source.dataset.css, location).href
      doc.head.append(css)
      const page = document.documentElement, scheme = () => doc.documentElement.setAttribute('data-scheme', page.dataset.scheme ?? '')
      scheme()
      new MutationObserver(scheme).observe(page, { attributeFilter: ['data-scheme'] }) // the header's Light, Dark and Auto
      if (!still) {
        body.contentEditable = 'true'
        body.role = 'textbox'
        body.ariaMultiLine = 'true'
        body.ariaLabel = name
        doc.execCommand('defaultParagraphSeparator', false, 'p')
        doc.execCommand('styleWithCSS', false, false)
        doc.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(changed, 200) })
        doc.addEventListener('selectionchange', state)
        doc.addEventListener('keydown', (e) => {
          if ((e.ctrlKey || e.metaKey) && e.key === 's') { e.preventDefault(); document.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true, bubbles: true })) }
        })
        doc.addEventListener('paste', (e) => {
          const copied = e.clipboardData.getData('text/html')
          if (!copied) return
          e.preventDefault()
          run('insertHTML', cleaned(copied))
        })
      }
      show(true)
    }, { once: true })

    // set from outside, such as a draft that's restored
    const again = () => { if (visual && source.value !== from) show(true) }
    source.addEventListener('change', again)
    addEventListener('pageshow', again)
    source.form?.addEventListener('submit', save, true)
    source.labels[0]?.addEventListener('click', () => { if (visual) body.focus() })
    source.before(bar, frame)
    source.after(note)
  }

  // The app's pictures, to choose one: the server draws them (pick-image.ets).
  let dialog, chosen
  async function look(query) {
    const res = await fetch('/_/collections/pick-image?' + new URLSearchParams(query))
    dialog.querySelector('div').innerHTML = res.ok ? await res.text() : '<p class="wrong">The pictures couldn\'t be loaded. Reload the page and try again.</p>'
  }
  function pick(source, then) {
    chosen = then
    if (!dialog) {
      dialog = document.createElement('dialog')
      dialog.className = 'pictures'
      dialog.ariaLabel = 'Choose an image'
      const close = document.createElement('button')
      close.type = 'button'
      close.textContent = 'Close'
      close.addEventListener('click', () => dialog.close())
      dialog.append(document.createElement('div'), close)
      dialog.addEventListener('submit', (e) => { e.preventDefault(); look(new FormData(e.target, e.submitter)) })
      dialog.addEventListener('change', (e) => { if (e.target.matches('select')) look({ from: e.target.value }) })
      dialog.addEventListener('click', (e) => {
        const path = e.target.closest('[data-image]')?.dataset.image
        if (!path) return
        dialog.close()
        chosen(path)
      })
      document.querySelector('main').append(dialog)
      look({})
    }
    dialog.showModal()
  }

  for (const source of document.querySelectorAll('textarea[data-html]')) edit(source)
}
