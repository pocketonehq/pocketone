// While a backup or a restore runs ([data-busy]), asks every few seconds whether it's done, then opens the list. After a
// restore the app restarts, so no answer means: ask again.
{
  const list = '/_/backups/'
  async function done() {
    try {
      const res = await fetch(list)
      return res.status < 500 && !new DOMParser().parseFromString(await res.text(), 'text/html').querySelector('[data-busy]')
    } catch {
      return false
    }
  }
  async function wait() {
    if (await done()) location.replace(list)
    else setTimeout(wait, 3500)
  }
  if (document.querySelector('[data-busy]')) setTimeout(wait, 3500)

  // <form data-once="Uploading…">: can't be sent twice
  for (const form of document.querySelectorAll('[data-once]')) {
    const button = form.querySelector('button:not([type=button])'), text = button.textContent
    form.addEventListener('submit', () => { button.disabled = true; button.textContent = form.dataset.once })
    addEventListener('pageshow', () => { button.disabled = false; button.textContent = text }) // back from the next page
  }

  // <form data-upload="address">: sends the file there in parts (parts.go), as one request can't be over 100 MB behind
  // Cloudflare or take over 5 minutes. A part that doesn't get through is sent again.
  for (const form of document.querySelectorAll('[data-upload]')) {
    const quiet = 60e3 // this long with nothing sent and no answer: the request won't go on
    const button = form.querySelector('button:not([type=button])'), input = form.querySelector('[type=file]')
    const shown = form.querySelector('[data-progress]'), bar = shown.querySelector('progress'), said = shown.querySelector('span')
    const mb = (bytes) => (bytes / 1024 / 1024).toFixed(1) + ' MB'
    const pause = (ms) => new Promise((done) => setTimeout(done, ms))
    let box, sending = false, id
    const problem = (text) => {
      sending = false
      shown.hidden = true
      button.disabled = false
      button.textContent = 'Upload'
      box?.remove()
      if (!text) return
      box = document.createElement('div')
      box.className = 'err'
      box.setAttribute('role', 'alert')
      box.textContent = text
      form.before(box)
    }
    const unsaved = window.unsavedChanges
    window.unsavedChanges = () => sending || unsaved?.() // closing the panel asks first
    window.savedChanges = () => { sending = false }
    addEventListener('beforeunload', (e) => { if (sending) e.preventDefault() })
    // what has arrived is no use without the rest
    const giveUp = () => { if (id) fetch(`${form.dataset.upload}?id=${id}`, { method: 'DELETE', keepalive: true }).catch(() => {}); id = undefined }
    addEventListener('pagehide', giveUp)
    input.addEventListener('change', () => problem(''))

    // The answer's JSON and its status, which is 0 when there was none.
    const ask = (method, query, body, progress) => new Promise((done) => {
      const req = new XMLHttpRequest()
      let timer
      const wait = () => { clearTimeout(timer); timer = setTimeout(() => req.abort(), quiet) }
      req.upload.addEventListener('progress', (e) => { wait(); progress?.(e.loaded) })
      req.addEventListener('loadend', () => {
        clearTimeout(timer)
        let answer = {}
        try { answer = JSON.parse(req.responseText) } catch {} // a proxy's own page
        done({ ...answer, status: req.status })
      })
      req.open(method, form.dataset.upload + query)
      req.send(body)
      wait()
    })
    const why = (res) => {
      if (res.status === 413) return 'The server in front of the app refused a part of the file for its size. Use S3 storage instead: turn it on for backups in Schedule and storage, and put the file in that bucket yourself. It\'s then in the list of backups here.'
      if (!res.status) return 'The connection to the app broke, and trying again didn\'t help. Check your connection, then upload the file again.'
      return res.message || `The upload failed: the server answered ${res.status}.`
    }

    // Sends the file and waits until it's saved. The result is what went wrong, '' for nothing.
    const upload = async (file) => {
      // Asks until there's an answer to go on with, or it's no use.
      const persist = async (ask, enough) => {
        for (let tries = 1; ; tries++) {
          const res = await ask()
          if (enough(res) || tries > 4 || (res.status && res.status !== 409 && res.status < 500)) return res
          said.textContent = 'No answer from the app. Trying again…'
          await pause(1000 * 2 ** tries)
        }
      }
      const start = await ask('POST', '', JSON.stringify({ name: file.name, size: file.size }))
      if (start.status !== 200) return why(start)
      id = start.id
      const show = (sent) => {
        bar.max = file.size
        bar.value = sent
        said.textContent = `${mb(sent)} of ${mb(file.size)}`
      }
      for (let at = 0; at < file.size;) {
        show(at)
        const part = file.slice(at, at + start.part)
        // a 409 with more than was sent before: the part had arrived, and only the answer was lost
        const res = await persist(() => ask('PUT', `?id=${id}&offset=${at}`, part, (sent) => show(at + Math.min(sent, part.size))), (res) => res.received > at)
        if (!(res.received > at)) return why(res)
        at = res.received
      }
      for (;;) {
        bar.removeAttribute('value')
        said.textContent = 'Sent. Saving it…'
        const res = await persist(() => ask('GET', `?id=${id}`), (res) => res.status === 200)
        if (res.status !== 200) return why(res)
        if (res.done) return ''
        if (res.message) return res.message
        await pause(1000)
      }
    }

    form.addEventListener('submit', async (e) => {
      e.preventDefault()
      const file = input.files[0]
      if (sending || !file) return
      problem('')
      sending = true
      button.disabled = true
      button.textContent = 'Uploading…'
      bar.removeAttribute('value')
      said.textContent = ''
      shown.hidden = false
      const wrong = await upload(file)
      giveUp()
      if (wrong) return problem(wrong)
      sending = false
      sessionStorage.setItem('superdash.said', 'Uploaded the backup.')
      location.assign(list)
    })
    addEventListener('pageshow', (e) => { if (e.persisted) problem('') }) // back from the next page
  }

  // <button data-cron="0 0 * * *">: a ready-made schedule
  for (const button of document.querySelectorAll('[data-cron]')) {
    button.addEventListener('click', () => {
      const input = document.getElementById('backups.cron')
      input.value = button.dataset.cron
      input.dispatchEvent(new Event('input', { bubbles: true }))
    })
  }
}
