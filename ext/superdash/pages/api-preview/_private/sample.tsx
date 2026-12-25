// A code sample, with its comments and strings colored. (Not code.tsx: include('code') is the dashboard's own.)
import * as ui from 'ui'

const string = /('(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*")/.source
const slashes = new RegExp(`(//.*|/\\*.*?\\*/)|${string}`, 'g')
const hash = new RegExp(`(#.*)|${string}`, 'g')

type Props = { text: string; lang?: string; id?: string; copy?: boolean }

export default ({ text, lang, id, copy }: Props) => {
  let out = '', at = 0
  for (const m of text.matchAll(lang === 'curl' ? hash : slashes)) {
    out += ui.escape(text.slice(at, m.index)) + (m[1] ? `<i>${ui.escape(m[1])}</i>` : `<b>${ui.escape(m[2])}</b>`)
    at = m.index + m[0].length
  }
  return ui.code(ui.html(out + ui.escape(text.slice(at))) as any, { id, copy: !!copy })
}
