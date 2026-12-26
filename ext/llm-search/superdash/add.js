// Adding files and URLs works without this, except folders, dropping, and being asked about each file.
{
  const form = document.querySelector('form[data-add]')
  if (form) {
    const bucket = form.dataset.add, progress = form.querySelector('[data-progress]')
    const [files, folder] = form.querySelectorAll('input[type=file]')
    const drop = form.querySelector('[data-drop]')
    form.querySelector('[data-folders]').hidden = false
    files.required = false

    const say = (text) => { progress.textContent = text }
    async function post(page, body) {
      const json = !(body instanceof FormData)
      const res = await fetch(`${bucket}/${page}`, { method: 'POST', headers: { Accept: 'application/json', ...(json && { 'Content-Type': 'application/json' }) }, body: json ? JSON.stringify(body) : body })
      const answer = await res.json().catch(() => ({}))
      if (!res.ok && res.status !== 409) throw new Error(answer.message || res.statusText)
      return { ...answer, asks: res.status === 409 }
    }
    const sure = () => form.elements.sure.checked
    // may tells whether to go on with a file or folder of this name
    async function may(name) {
      if (sure()) return true
      const { question } = await post('exists', { name })
      return !question || confirm(question)
    }

    async function addFile(file) {
      say(`Adding ${file.name}`)
      if (file.size > (/\.zip$/i.test(file.name) ? 100 : 10) << 20) throw new Error('it is too large')
      const there = (await post('exists', { name: file.name })).question
      if (there && !sure() && !confirm(there)) return
      const send = (yes) => {
        const data = new FormData()
        if (yes) data.set('sure', 'on')
        data.set('file', file)
        return post('add', data)
      }
      const { asks, message } = await send(there || sure())
      if (asks && confirm(message)) await send(true)
    }

    // what the server leaves out of zips and repositories too
    const skipDirs = ['node_modules', 'vendor', '__pycache__']
    const lockfiles = ['package-lock.json', 'yarn.lock', 'pnpm-lock.yaml', 'bun.lockb', 'go.sum', 'Cargo.lock', 'composer.lock', 'Gemfile.lock', 'poetry.lock', 'uv.lock']
    function skipped(path) {
      const parts = path.split('/'), name = parts.pop()
      return name.startsWith('.') || lockfiles.includes(name) || parts.some((p) => p.startsWith('.') || skipDirs.includes(p))
    }
    async function addFolder(source, all) {
      if (!(await may(source))) return
      const keep = [], failed = []
      const wanted = all.filter(({ path, file }) => !skipped(path) && file.size <= 1 << 20)
      for (const [i, { path, file }] of wanted.entries()) {
        say(`${source}: ${i + 1} of ${wanted.length}, ${path}`)
        try {
          const text = await file.text()
          if (text.includes('\0')) continue // binary
          await post('folder', { source, path, text })
          keep.push(path)
        } catch (e) {
          failed.push({ path, why: e.message })
        }
      }
      if (!keep.length) throw new Error(failed[0]?.why ?? 'there are no text files in it')
      await post('folder', { source, keep: [...keep, ...failed.map((f) => f.path)] })
      if (failed.length) throw new Error(`${failed.length} not added. ${failed[0].path}: ${failed[0].why}`)
    }

    // a dropped folder's files, by their path in it
    async function filesIn(dir, prefix = '') {
      const reader = dir.createReader(), out = []
      for (;;) {
        const some = await new Promise((yes, no) => reader.readEntries(yes, no)) // up to 100 at a time
        if (!some.length) return out
        for (const e of some) {
          if (skipped(prefix + e.name + (e.isDirectory ? '/x' : ''))) continue
          if (e.isDirectory) out.push(...await filesIn(e, prefix + e.name + '/'))
          else out.push({ path: prefix + e.name, file: await new Promise((yes, no) => e.file(yes, no)) })
        }
      }
    }

    // run does each job in turn, then goes to the bucket, or stays to say what failed
    let busy = false
    async function run(jobs) {
      if (busy || !jobs.length) return
      busy = true
      const problems = []
      for (const { name, go } of jobs) {
        try { await go() } catch (e) { problems.push(`${name}: ${e.message}`) }
      }
      busy = false
      if (!problems.length) return location.assign(bucket)
      progress.replaceChildren(...problems.map((p) => Object.assign(document.createElement('div'), { role: 'alert', textContent: p })))
    }
    const fileJobs = (list) => [...list].map((f) => ({ name: f.name, go: () => addFile(f) }))

    form.addEventListener('submit', (e) => {
      e.preventDefault()
      const inFolder = [...folder.files], source = inFolder[0]?.webkitRelativePath.split('/')[0]
      const all = inFolder.map((file) => ({ file, path: file.webkitRelativePath.slice(source.length + 1) }))
      const jobs = [...fileJobs(files.files), ...(source ? [{ name: source, go: () => addFolder(source, all) }] : [])]
      if (!jobs.length) say('Choose a file or a folder.')
      run(jobs)
    })
    drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('over') })
    drop.addEventListener('dragleave', () => drop.classList.remove('over'))
    drop.addEventListener('drop', (e) => {
      e.preventDefault()
      drop.classList.remove('over')
      // both are gone once this returns
      const entries = [...e.dataTransfer.items].map((i) => i.webkitGetAsEntry()).filter(Boolean)
      const dropped = [...e.dataTransfer.files]
      run(entries.length
        ? entries.map((en) => ({ name: en.name, go: async () => en.isDirectory ? addFolder(en.name, await filesIn(en)) : addFile(await new Promise((yes, no) => en.file(yes, no))) }))
        : fileJobs(dropped))
    })
  }

  // a URL's kind, once typing pauses
  const url = document.querySelector('[data-detect]')
  if (url) {
    const said = document.querySelector('[data-detected]'), kinds = [...document.querySelectorAll('input[name=kind]')]
    let timer, chosen = kinds.some((k) => k.checked && k.value)
    for (const k of kinds) k.addEventListener('change', () => { chosen = true })
    url.addEventListener('input', () => {
      clearTimeout(timer)
      said.textContent = ''
      if (!chosen) kinds[0].checked = true
      const at = url.value.trim()
      if (!/^https?:\/\/[^/]+\.[^/]+/.test(at)) return
      timer = setTimeout(async () => {
        said.textContent = "Asking the server whether it's a Git repository…"
        const res = await fetch(url.dataset.detect, { method: 'POST', body: new URLSearchParams({ url: at }) }).catch(() => null)
        if (url.value.trim() !== at) return
        const kind = res?.ok && (await res.json()).kind
        said.textContent = kind === 'git' ? "It's a Git repository." : kind === 'page' ? "It isn't a Git repository, so it's read as a web page." : ''
        if (kind && !chosen) kinds.find((k) => k.value === kind).checked = true
      }, 600)
    })
  }
}
