// A block of code, with its comments and strings colored.
const string = /('(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*")/.source
const slashes = new RegExp(`(//.*|/\\*.*?\\*/)|${string}`, 'g')
const hash = new RegExp(`(#.*)|${string}`, 'g')

type Props = { text: string; lang?: string; id?: string; copy?: boolean }

export default ({ text, lang, id, copy }: Props) => {
  const out: any[] = []
  let at = 0
  for (const m of text.matchAll(lang === 'curl' ? hash : slashes)) {
    out.push(text.slice(at, m.index), m[1] ? <i>{m[1]}</i> : <b>{m[2]}</b>)
    at = m.index + m[0].length
  }
  return <div class="sample"><pre id={id}>{out}{text.slice(at)}</pre>{copy && <button type="button" data-copy-from={id}>Copy</button>}</div>
}
