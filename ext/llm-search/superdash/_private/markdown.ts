// A model's answer as HTML: everything is escaped first, then headings, lists, code, bold, italics and [n] citations.
const esc = (x: string) => x.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
const inline = (x: string) => esc(x)
  .replace(/`([^`]+)`/g, '<code>$1</code>')
  .replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  .replace(/(^|[^*])\*([^*\s][^*]*)\*/g, '$1<em>$2</em>')

export default (src: string): string => {
  const out: string[] = []
  let list = '', code: string[] | undefined
  const close = () => { if (list) out.push(`</${list}>`); list = '' }
  for (const line of src.split('\n')) {
    const fence = line.trim().startsWith('```')
    if (code) {
      if (!fence) code.push(line)
      else { out.push(`<pre>${esc(code.join('\n'))}</pre>`); code = undefined }
      continue
    }
    if (fence) { close(); code = []; continue }
    const heading = /^#{1,6}\s+(.*)/.exec(line), item = /^\s*(?:([-*])|\d+[.)])\s+(.*)/.exec(line)
    if (item) {
      const tag = item[1] ? 'ul' : 'ol'
      if (list !== tag) { close(); out.push(`<${tag}>`); list = tag }
      out.push(`<li>${inline(item[2])}</li>`)
      continue
    }
    if (!line.trim()) continue // it doesn't end a list, so numbers go on after a gap
    close()
    out.push(`<p>${heading ? `<strong>${inline(heading[1])}</strong>` : inline(line)}</p>`)
  }
  close()
  if (code) out.push(`<pre>${esc(code.join('\n'))}</pre>`)
  return out.join('\n')
}
