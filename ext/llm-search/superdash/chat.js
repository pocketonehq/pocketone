// Shows an answer as it's written. Without this, the page comes back with the whole of it.
{
  const form = document.querySelector('form[data-chat]')
  if (form) {
    const { question, turns } = form.elements, button = form.querySelector('button.primary'), list = form.querySelector('[data-turns]')
    question.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); form.requestSubmit() }
    })
    form.addEventListener('change', () => {
      const n = form.querySelectorAll('[name=bucket]:checked').length, said = form.querySelector('[data-picked]')
      if (said) said.textContent = n ? 'Buckets: ' + n : 'Every bucket'
    })
    form.addEventListener('submit', async (e) => {
      e.preventDefault()
      const asked = question.value.trim()
      if (!asked || button.disabled) return
      const body = new URLSearchParams(new FormData(form))
      const turn = document.createElement('article'), answer = document.createElement('p')
      answer.className = 'search-answer writing'
      answer.textContent = 'Working…'
      turn.append(Object.assign(document.createElement('h2'), { textContent: asked }), answer)
      list.append(turn)
      document.querySelector('[data-again]').hidden = false
      question.value = ''
      button.disabled = true
      let text = '', done
      try {
        const res = await fetch('/_/llm-search/answer', { method: 'POST', body })
        if (!res.ok) throw new Error()
        const reader = res.body.pipeThrough(new TextDecoderStream()).getReader()
        for (let rest = ''; !done;) {
          const { value, done: over } = await reader.read()
          if (over) break
          const events = (rest + value).split('\n\n')
          rest = events.pop()
          for (const event of events) {
            const data = /^data: ?(.*)$/m.exec(event)?.[1]
            if (!data) continue
            const said = JSON.parse(data)
            if (said.turn) done = said
            else answer.textContent = text += said.text
          }
        }
      } catch { /* said below */ }
      if (done) {
        turn.outerHTML = done.html
        turns.value = JSON.stringify([...JSON.parse(turns.value), done.turn])
      } else {
        answer.className = ''
        answer.role = 'alert'
        answer.textContent = "The answer didn't arrive. Try again."
        question.value ||= asked
      }
      button.disabled = false
      question.placeholder = 'A follow-up'
      question.focus()
      form.scrollIntoView({ block: 'end' })
    })
  }
}
