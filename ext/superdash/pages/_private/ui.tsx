// The dashboard's kit: what its pages and everyone else's are made of, so they look and work alike. /_/kit shows each one.
//
//   <% const ui = require('ui') %>
//   <%- ui.button({ label: 'Save', primary: true }) %>
//   <%- ui.buttons(ui.button({ label: 'Edit', href: 'edit' }), ui.button({ label: 'Delete', danger: true })) %>
//
// Each is a function that returns HTML. Text given to one is escaped; what another one returned isn't, so they nest:
// content comes after the options, as further arguments. ui.html() marks text of your own as HTML.
//
// A function's options beyond the ones it names become attributes of its element: name, value, form, disabled,
// 'aria-label', 'data-stay', ...
import chartOf from './chart'

type Content = any
type Attrs = { [attribute: string]: any }
type Tone = 'ok' | 'bad' | 'warn' | 'info'

const raw = (s: string) => ({ __html: s, toString: () => s })

/** Text made safe to put in HTML of your own. */
export const escape = (s: any) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!)

/** Text that's HTML already, which the kit doesn't escape. */
export const html = (s: any) => raw(String(s ?? ''))

// ---- icons ----

// What's inside each icon's <svg>, for the ones this runtime has drawn. They're Lucide's (ext/superdash/icons), every
// one of them there by name; a runtime only ever holds the ones its pages asked for.
const drawn: { [name: string]: string } = {}
const iconName = /^[a-z0-9]+(-[a-z0-9]+)*$/

function inside(name: string): string {
  let s = drawn[name]
  if (s === undefined) {
    try {
      if (iconName.test(name)) s = require('./icons/' + name + '.json')
    } catch {}
    if (s === undefined) throw new Error(`superdash: there's no icon called "${name}". The names are Lucide's: search them at /_/kit/icons.`)
    drawn[name] = s
  }
  return s
}

/** An icon by its Lucide name, such as 'database'. It has the color of the text around it. With a label it's read out;
 * without one it's decoration. Markup that starts with <svg is drawn as it is, for an icon of your own. */
export function icon(name: string, label?: string) {
  if (/^\s*<svg[\s>]/.test(name)) return raw(name.replace(/<svg/, '<svg class="icon" aria-hidden="true"'))
  inside(name) // an unknown name fails here, where it's written
  return label
    ? <svg class="icon" role="img" aria-label={label}><use href={'#i-' + name} /></svg>
    : <svg class="icon" aria-hidden="true"><use href={'#i-' + name} /></svg>
}

/** Icons a page's script draws later: <svg class="icon"><use href="#i-pin"></svg>. Nothing is shown here. */
export const icons = (...names: string[]) => <template data-icons>{names.map((n) => icon(n))}</template>

/** The drawings of every icon in page, once each, however often it's shown. The layout puts it at the end of the page. */
export function sprite(page: string) {
  const names = new Set<string>()
  for (const m of page.matchAll(/href="#i-([a-z0-9-]+)"/g)) names.add(m[1])
  if (!names.size) return ''
  return raw('<svg class="sprite" aria-hidden="true">' + [...names].map((n) => `<symbol id="i-${n}" viewBox="0 0 24 24">${inside(n)}</symbol>`).join('') + '</svg>')
}

// ---- buttons ----

type Button = Attrs & { label?: Content; icon?: string; primary?: boolean; danger?: boolean; small?: boolean; href?: string }

/** A button, or with href a link that looks like one. Without a label it's an icon alone, and title names it. */
export function button({ label, icon: i, primary, danger, small, href, ...attrs }: Button) {
  const bare = label === undefined || label === ''
  const cls = ['button', primary && 'primary', danger && 'danger', small && 'small', bare && 'icon-only'].filter(Boolean).join(' ')
  if (bare) attrs = { 'aria-label': attrs.title, ...attrs }
  const content = <>{i ? icon(i) : ''}{label}</>
  return href === undefined ? <button class={cls} {...attrs}>{content}</button> : <a class={cls} href={href} {...attrs}>{content}</a>
}

/** A link. Text in a template needs none of this: it's for a link among a function's content, such as a table's cell. */
export const link = (label: Content, href: string, attrs: Attrs = {}) => <a {...attrs} href={href}>{label}</a>

/** A small form among a function's content, such as a select and its button in a heading. */
export const form = (attrs: Attrs, ...content: Content[]) => <form {...attrs}>{content}</form>

/** Text that matters less: smaller and grey. In a template, <small> is the same. */
export const muted = (...content: Content[]) => <small>{content}</small>

/** A name as code writes it, such as a field's or a file's. */
export const mono = (text: Content) => <code>{text}</code>

/** What a page is for, in a sentence or two under its title. Most pages need none. */
export const lead = (...content: Content[]) => <p class="lead">{content}</p>

/** A row of buttons. */
export const buttons = (...content: Content[]) => <div class="bar">{content}</div>

/** A row above a table or a list: a search box, selects, buttons. ui.spacer pushes what follows to the right. */
export const toolbar = (...content: Content[]) => <div class="bar toolbar">{content}</div>
export const spacer = raw('<span class="spacer"></span>')

/** A heading inside a page, with the buttons that go with it on its right. */
export const heading = (title: Content, ...actions: Content[]) => <div class="bar heading"><h2>{title}</h2>{actions}</div>

/** What a page that asks first ends with: the button that does it, and a way back. fields are sent along, hidden. */
export function confirm({ label, cancel, cancelLabel = 'Cancel', danger, icon: i, fields = {}, ...attrs }: Attrs & { label?: Content; cancel: string; cancelLabel?: string; danger?: boolean; icon?: string; fields?: { [name: string]: any } }) {
  return <form method="post" class="bar" {...attrs}>
    {Object.entries(fields).map(([name, value]) => <input type="hidden" name={name} value={value} />)}
    {label === undefined ? '' : button({ label, icon: i, danger, primary: !danger })}
    {button({ label: cancelLabel, href: cancel, 'data-back': true })}
  </form>
}

// ---- where you are ----

type Tab = { label: Content; href: string; current?: boolean | 'page' | 'true' }

/** Tabs: links to pages side by side, one of them current. label names them for screen readers. */
export function tabs(label: string, list: Tab[]) {
  return <nav class="tabs" aria-label={label}><ul>
    {list.map((t) => <li><a href={t.href} aria-current={t.current === true ? 'page' : t.current || undefined}>{t.label}</a></li>)}
  </ul></nav>
}

/** One joined control that switches between ways to look at a page, below its tabs. */
export function views(label: string, list: (Tab & { icon?: string })[]) {
  return <nav class="views" aria-label={label}>
    {list.map((t) => <a href={t.href} aria-current={t.current === true ? 'page' : t.current || undefined}>{t.icon ? icon(t.icon) : ''}{t.label}</a>)}
  </nav>
}

/** A page's heading: the pages above it, its title, and buttons on the right. The layout draws it from the page's
 * title, data.parents and the 'actions' slot; a page only calls this for a second one. */
export function header({ title, parents = [], level = 1 }: { title: Content; parents?: { label: Content; href: string }[]; level?: 1 | 2 }, ...actions: Content[]) {
  return <div class="head">
    {parents.length ? <nav class="crumbs" aria-label="You are in">{icon('chevron-left')}{parents.map((p) => <><a href={p.href}>{p.label}</a><span aria-hidden="true">/</span></>)}</nav> : ''}
    <div class="title">{level === 1 ? <h1>{title}</h1> : <h2>{title}</h2>}{actions.length ? <div class="bar">{actions}</div> : ''}</div>
  </div>
}

// ---- inputs ----

type Field = { label?: Content; help?: Content; error?: Content; id?: string; required?: boolean }
type Control = Attrs & Field & { name?: string }

const described = (id: string | undefined, help: Content, error: Content) =>
  [help && id + '-help', error && id + '-error'].filter(Boolean).join(' ') || undefined

// The attributes every input has, in one order.
function wired({ label, help, error, ...attrs }: Control) {
  const { role, type, name, id = name, required, ...rest } = attrs
  return { role, type, id, name, 'aria-describedby': described(id, help, error), 'aria-invalid': error ? 'true' : undefined, required, ...rest }
}

/** A label, the input given after the options, a line of help and what's wrong with it. id is the input's. */
export function field({ label, help, error, id, required }: Field, ...control: Content[]) {
  return <div class="field">
    {label === undefined ? '' : <label for={id}>{label}{required ? ' *' : ''}</label>}
    {control}
    {help ? <p class="help" id={id + '-help'}>{help}</p> : ''}
    {error ? <p class="wrong" id={id + '-error'}>{error}</p> : ''}
  </div>
}

// An input in its field. One without label, help or error is the input alone, for a toolbar ('aria-label' names it).
function inField(o: Control, control: Content) {
  if (o.label === undefined && !o.help && !o.error) return control
  return field({ label: o.label, help: o.help, error: o.error, id: o.id ?? o.name, required: o.required }, control)
}

/** A line of text, or with type a number, date, datetime-local, email, url, color, ... */
export const input = (o: Control) => inField(o, <input {...wired(o)} />)

/** Several lines of text. code: 'sql', 'filter', 'json' or 'html' colors it, and true is plain code. */
export function textarea({ value, code, ...o }: Control & { value?: any; code?: boolean | string }) {
  const more = code ? { class: 'code', spellcheck: 'false', 'data-code': code === true ? undefined : code } : {}
  // the browser drops a line break right after <textarea>, so one of the text's own would be lost
  return inField(o, <textarea {...wired({ ...o, ...more })}>{'\n' + (value ?? '')}</textarea>)
}

type Option = string | { value: string; label?: Content }
const option = (o: Option) => (typeof o === 'string' ? { value: o, label: o } : { label: o.value, ...o })

/** One of several, from a list. */
export function select({ value = '', options, ...o }: Control & { value?: string; options: Option[] }) {
  return inField(o, <select {...wired(o)}>{options.map(option).map((x) => <option value={x.value} selected={x.value === value}>{x.label}</option>)}</select>)
}

function tick(kind: 'checkbox' | 'switch', { label, help, error, checked, ...o }: Control & { checked?: boolean }) {
  const id = o.id ?? o.name
  return <>
    <label class="check"><input {...wired({ help, error, ...o, type: 'checkbox', role: kind === 'switch' ? 'switch' : undefined })} checked={!!checked} /> <span>{label}</span></label>
    {help ? <p class="help" id={id + '-help'}>{help}</p> : ''}
    {error ? <p class="wrong" id={id + '-error'}>{error}</p> : ''}
  </>
}

/** A box to tick. */
export const checkbox = (o: Control & { checked?: boolean }) => tick('checkbox', o)

/** A switch: a setting that's on or off. It's sent like a checkbox. */
export const toggle = (o: Control & { checked?: boolean }) => tick('switch', o)

/** One of a few, all shown. With many: true any number of them, and value is a list. */
export function radios({ label, help, error, name, id = name, value, options, many, ...attrs }: Control & { value?: string | string[]; options: Option[]; many?: boolean }) {
  const on = (v: string) => (many ? ((value as string[]) ?? []).includes(v) : v === value)
  return <fieldset class="group" aria-describedby={described(id, help, error)} {...attrs}>
    <legend>{label}</legend>
    {options.map(option).map((x) => <label class="check"><input type={many ? 'checkbox' : 'radio'} name={name} value={x.value} checked={on(x.value)} /> <span>{x.label}</span></label>)}
    {help ? <p class="help" id={id + '-help'}>{help}</p> : ''}
    {error ? <p class="wrong" id={id + '-error'}>{error}</p> : ''}
  </fieldset>
}

/** A file to upload. */
export const file = (o: Control) => inField(o, <input {...wired({ ...o, type: 'file' })} />)

/** A password, key or token. It's never sent back to the page: saved says there is one, and leaving the input empty
 * keeps it. A button shows what's typed. */
export function secret({ saved, ...o }: Control & { saved?: boolean }) {
  return inField(o, <input {...wired({ ...o, type: 'password', required: o.required && !saved, autocomplete: 'new-password', placeholder: saved ? 'Set. Type to replace it.' : o.placeholder || 'Not set' })} />)
}

/** A search box that sends the page's address again with ?q=. clear is where to go without the search. Inputs given
 * after the options are filters sent with it, beside the box: choosing one searches. ui.filters keeps several of them, or
 * ones to type in, behind a button. */
export function search({ value = '', name = 'q', label = 'Search', placeholder, clear, fields = {}, ...attrs }: Attrs & { value?: string; name?: string; label?: string; placeholder?: string; clear?: string; fields?: { [name: string]: any } }, ...filters: Content[]) {
  return <form role="search">
    <div class="searchbox">
      <button class="icon-only" title="Search" aria-label="Search">{icon('search')}</button>
      <input type="search" name={name} value={value} placeholder={placeholder ?? label} aria-label={label} {...attrs} />
      {value && clear !== undefined ? <a href={clear}>Clear</a> : ''}
    </div>
    {Object.entries(fields).map(([n, v]) => (v ? <input type="hidden" name={n} value={v} /> : ''))}
    {filters}
  </form>
}

/** Filters behind a button, for ui.search. on is how many are in use, which the button says. */
export function filters({ on = 0, label = 'Filters' }: { on?: number; label?: string }, ...inputs: Content[]) {
  return <details class="menu filters"><summary class="button">{icon('sliders-horizontal')}{label}{on ? <span class="badge">{on}</span> : ''}</summary><div>{inputs}{button({ label: 'Apply', primary: true })}</div></details>
}

/** What can be done with the rows that are ticked. It's there once one is. */
export const selected = (...content: Content[]) => <div class="foot when-ticked"><div class="bar"><span class="muted" data-ticked>With the ticked ones:</span>{content}</div></div>

// ---- tables and lists ----

type Column = string | { label: Content; sort?: 'ascending' | 'descending' | ''; href?: string; numeric?: boolean; end?: boolean; nowrap?: boolean; clip?: boolean; unseen?: boolean }
type Row = Content[] | { cells: Content[]; id?: string; attrs?: Attrs }
type Table = Attrs & {
  columns: Column[]
  rows: Row[]
  /** What to say when there are no rows. Without it, the empty table is drawn. */
  empty?: Content
  /** Boxes to tick rows with: the name they're sent under (a row's id is the value), and what the box for all says. */
  select?: { name: string; all: string }
  /** Attributes of the rows' <tbody>. */
  body?: Attrs
}

/** A table in a frame that scrolls sideways. A column with href has a heading that sorts, sort says which way it's
 * sorted now; numeric is for numbers; end is for a row's own buttons, on the right; nowrap keeps a cell on one line,
 * and clip also cuts a long one short with an ellipsis, for a table whose rows open the whole value. */
export function table({ columns, rows, empty: none, select: sel, body, ...attrs }: Table) {
  if (!rows.length && none !== undefined) return typeof none === 'string' ? empty({ title: none }) : none
  const cols = columns.map((c) => (typeof c === 'string' ? { label: c } : c))
  const cls = (c: Exclude<Column, string>) => [c.numeric && 'num', c.end && 'end', c.nowrap && 'line', c.clip && 'clip'].filter(Boolean).join(' ') || undefined
  return <div class="scroll"><table {...attrs}>
    <thead><tr>
      {sel ? <th class="tick"><input type="checkbox" data-all aria-label={sel.all} /></th> : ''}
      {cols.map((c) => <th scope="col" class={cls(c)} aria-sort={c.sort || undefined}>
        {c.href ? <a href={c.href}>{c.label}{c.sort ? icon(c.sort === 'descending' ? 'arrow-down' : 'arrow-up') : ''}</a> : c.unseen ? <span class="unseen">{c.label}</span> : c.label}
      </th>)}
    </tr></thead>
    <tbody {...body}>
      {rows.map((r) => {
        const row = Array.isArray(r) ? { cells: r } : r
        return <tr {...row.attrs}>
          {sel ? <td class="tick"><input type="checkbox" name={sel.name} value={row.id} aria-label={'Select ' + row.id} /></td> : ''}
          {row.cells.map((cell, i) => <td class={cols[i] && cls(cols[i])}>{cell}</td>)}
        </tr>
      })}
    </tbody>
  </table></div>
}

/** Names and their values, such as one record's. A pair without a value is left out. */
export function list(pairs: [Content, Content][]) {
  return <dl>{pairs.filter(([, v]) => v !== undefined && v !== null && v !== '').map(([k, v]) => <><dt>{k}</dt><dd>{v}</dd></>)}</dl>
}

/** What's there instead of a list with nothing in it, and the buttons to add the first. */
export function empty({ title, text, icon: i }: { title: Content; text?: Content; icon?: string }, ...actions: Content[]) {
  return <div class="empty">{i ? icon(i) : ''}<strong>{title}</strong>{text ? <p>{text}</p> : ''}{actions.length ? <div class="bar">{actions}</div> : ''}</div>
}

// ---- what a page says ----

/** A word or two about a thing's state. A tone gives it a color and a dot. */
export const badge = (label: Content, tone?: Tone) => <span class={tone ? 'badge ' + tone : 'badge'}>{label}</span>

/** A box that says something: 'bad' is a problem (read out at once), 'ok' what was done, 'warn' a warning, 'info' a note.
 * In a template, <div role="alert">, <div role="status"> and <div role="note"> are the same boxes around markup of your own. */
export function notice(tone: Tone, ...content: Content[]) {
  if (tone === 'bad') return <div role="alert">{content}</div>
  if (tone === 'ok') return <div role="status">{content}</div>
  return <div role="note" class={tone === 'warn' ? 'warn' : undefined}>{content}</div>
}

/** Cards side by side, as many as fit. */
export const cards = (...content: Content[]) => <div class="cards">{content}</div>

/** A box around things that belong together. In a template, <article> is the same box. */
export const card = (title: Content, ...content: Content[]) => <article>{title ? <h2>{title}</h2> : ''}{content}</article>

/** A number with its name, and a note under it. ui.stats puts several side by side. */
export const stat = (label: Content, value: Content, note?: Content) => <div class="stat"><span>{label}</span><strong>{value}</strong>{note ? <small>{note}</small> : ''}</div>
export const stats = (...content: Content[]) => <div class="stats">{content}</div>

/** Something that opens when its line is clicked. In a template, <details><summary> is the same. */
export const details = (summary: Content, ...content: Content[]) => <details><summary>{summary}</summary>{content}</details>

/** A button that opens a list of buttons: the less usual things to do, or with primary the page's
 * main one when it comes in kinds. It works without scripts. */
export function menu({ label, icon: i = label === undefined ? 'ellipsis' : undefined, title, primary }: { label?: Content; icon?: string; title?: string; primary?: boolean }, ...items: Content[]) {
  const bare = label === undefined
  return <details class="menu"><summary class={['button', bare && 'icon-only', primary && 'primary'].filter(Boolean).join(' ')} aria-label={bare ? title ?? 'More' : undefined} title={title}>{i ? icon(i) : ''}{label}</summary><div>{items}</div></details>
}

/** A value with a button that copies it, such as an id. */
export function copy(value: string, label = 'Copy') {
  return <span class="copy"><code>{value}</code>{button({ icon: 'copy', small: true, type: 'button', title: label, 'data-copy': value })}</span>
}

/** Code or other text as it's written, with a button to copy it. lang ('json', 'sql', 'filter', 'html') colors it. */
export function code(text: string, { lang, id, copy: copies = true }: { lang?: string; id?: string; copy?: boolean } = {}) {
  return <div class="codebox"><pre id={id} data-code={lang} tabindex="0">{text}</pre>{copies ? button({ icon: 'copy', small: true, type: 'button', title: 'Copy', ...(id ? { 'data-copy-from': id } : { 'data-copy': text }) }) : ''}</div>
}

/** A bar chart: { title, points: [{ label, value, text?, href? }] }. */
export const chart = chartOf
