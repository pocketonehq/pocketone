// The sidebar and tabs, made of every folder's +superdash.ts.

import { icon as drawIcon } from './ui'

type Tab = { label: string; href: string; current?: 'page' | 'true' }
type Group = { label: string; tabs: Tab[] }
type Item = { label: string; icon: any; tabs: Tab[]; groups?: Group[]; settings?: string; current?: 'page' | 'true' }
type Named = superdash.Options & { name: string }

// The sidebar's sections, which aren't links, and the usual items in each. What's done often is an item of its own; what's
// set up once is a page in Settings, which has a list of its own.
const settings = 'Settings'
const sections = [
  { label: 'Data', items: ['Collections', 'Database'] },
  { label: 'Features', items: ['Mail', 'AI', 'Billing'] }, // and the items folders name themselves
  { label: 'System', items: ['Logs', 'Backups', 'Scheduled jobs'] },
  { label: '', items: [settings] }, // at the bottom, without a name
]

// The usual groups in Settings, in order. Others go after them.
const groups = ['App', 'Access', 'Mail', 'AI', 'Billing', 'Search engines', 'Server']

// The usual items' icons, and the one for an item whose folders name none.
const icons: { [item: string]: string } = {
  Collections: 'table-2', Database: 'database', Mail: 'mail', AI: 'sparkles', Billing: 'credit-card', Logs: 'scroll-text', Backups: 'archive', 'Scheduled jobs': 'clock',
  [settings]: 'settings',
}
const anyIcon = 'puzzle'

/** Whether the app hides what changes its collections (Settings > General), against accidents on a live app. */
export const locked = (ctx: pages.Context): boolean => ctx.app.settings().meta.hideControls

const isSuperuser = (ctx: pages.Context) => ctx.auth!.isSuperuser()

/** What the +superdash.ts of folder name exports. A folder without one has no place in the sidebar, and is for superusers. */
export function optionsOf(ctx: pages.Context, name: string): Named {
  const file = [...ctx.req.event.get('superdash').folders].find((f: string) => f.startsWith(name + '/'))
  return { name, ...(file ? require('../' + file) : {}) }
}

/** Whether the signed-in account may open the folder's pages. */
export function allowed(options: Named, ctx: pages.Context): boolean {
  return options.allow ? options.allow(ctx) === true : isSuperuser(ctx)
}

/** The address of a folder's page. */
export function href(folder: string, path = ''): string {
  return ['/_', folder, ...path.split('/').map(encodeURIComponent)].join('/')
}

type Part = { order: number; tabs: Tab[]; icon?: string; group?: string; folder: string }

function menu(ctx: pages.Context) {
  const here = ctx.req.url.pathname.replace(/\/$/, '') // decoded
  const found: Record<string, Part[]> = {}
  let current: { heading: string; tab?: Tab; exact: boolean } | undefined // the place with the longest address this page is under
  let longest = 0
  const place = (heading: string, at: string, tab?: Tab) => {
    if ((here !== at && !here.startsWith(at + '/')) || at.length <= longest) return
    longest = at.length
    current = { heading, tab, exact: here === at }
  }
  for (const name of [...ctx.req.event.get('superdash').folders].map((f: string) => f.split('/')[0])) {
    let options: Named, items: superdash.MenuItem[]
    try {
      options = optionsOf(ctx, name)
      if (!allowed(options, ctx)) continue
      items = (typeof options.menu === 'function' ? options.menu(ctx) : options.menu) ?? []
    } catch (e) {
      // a broken folder is left out, so the rest of the dashboard works
      ctx.log.error(`superdash: ${name}/+superdash.ts failed:`, String(e))
      continue
    }
    for (const { heading, order = 100, tabs, icon, group } of items) {
      const links = tabs.map(({ label, path }): Tab => {
        const tab: Tab = { label, href: href(name, path) }
        place(heading, path ? `/_/${name}/${path}` : `/_/${name}`, tab)
        return tab
      })
      if (!tabs.length) place(heading, '/_/' + name) // its pages are reached from the item's others
      ;(found[heading] ??= []).push({ order, tabs: links, icon, group, folder: name })
    }
  }
  if (current?.tab) current.tab.current = current.exact ? 'page' : 'true'

  const item = (label: string): Item => {
    const parts = found[label].sort((a, b) => a.order - b.order)
    let list: Group[] | undefined
    if (label === settings) {
      const named = parts.map((p) => p.group ?? 'App')
      list = [...groups, ...named].filter((g, i, all) => named.includes(g) && all.indexOf(g) === i)
        .map((g) => ({ label: g, tabs: parts.filter((p) => (p.group ?? 'App') === g).flatMap((p) => p.tabs) })).filter((g) => g.tabs.length)
    }
    const tabs = (list ?? parts).flatMap((p) => p.tabs)
    // the icon of the first folder that names one
    const named = parts.find((p) => p.icon)
    let icon
    try {
      icon = drawIcon(named?.icon ?? icons[label] ?? anyIcon)
    } catch (e) {
      // a wrong name is said in the log, and the item keeps its place
      ctx.log.error(`superdash: ${named!.folder}/+superdash.ts, the icon of "${label}":`, String(e))
      icon = drawIcon(anyIcon)
    }
    // the group in Settings that sets this item up
    const setup = label === settings ? undefined : found[settings]?.filter((p) => p.group === label).sort((a, b) => a.order - b.order).flatMap((p) => p.tabs)[0]
    return { label, icon, tabs, groups: list, settings: setup?.href, current: current?.heading !== label ? undefined : current.tab === tabs[0] ? current.tab.current : 'true' }
  }
  const usual = sections.flatMap((s) => s.items)
  const own = Object.keys(found).filter((h) => !usual.includes(h))
  return sections
    .map((s) => ({
      label: s.label,
      items: [...s.items, ...(s.label === 'Features' ? own : [])].filter((h) => found[h]?.some((p) => p.tabs.length)).map(item),
    }))
    .filter((s) => s.items.length)
}

/** What the folders put on the home page, lower order first. */
export function home(ctx: pages.Context): superdash.HomeCard[] {
  const cards = [...ctx.req.event.get('superdash').folders].map((f: string) => f.split('/')[0]).flatMap((name) => {
    try {
      const options = optionsOf(ctx, name)
      if (!options.home || !allowed(options, ctx)) return []
      const made = options.home(ctx)
      return (Array.isArray(made) ? made : made ? [made] : []).map((c) => ({ ...c, href: c.path === undefined ? undefined : href(name, c.path.replace(/\?.*/, '')) + (/\?.*/.exec(c.path)?.[0] ?? '') }))
    } catch (e) {
      // one that fails is left out, so the rest of the page works
      ctx.log.error(`superdash: the home card of ${name}/+superdash.ts failed:`, String(e))
      return []
    }
  })
  return cards.sort((a, b) => (a.order ?? 100) - (b.order ?? 100))
}

/** The color of text on a background of color (#rgb or #rrggbb): white, or black where white is hard to read. */
export function onColor(color: string): string {
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(color.trim())?.[1]
  if (!hex) return '#fff'
  const [r, g, b] = (hex.length === 3 ? [...hex].map((c) => c + c) : hex.match(/../g)!).map((c) => {
    const v = parseInt(c, 16) / 255
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
  })
  const light = 0.2126 * r + 0.7152 * g + 0.0722 * b
  // contrast with white is 1.05 / (light + 0.05). Under 4.5 it's too little for text, and black then has at least 4.6.
  return 1.05 / (light + 0.05) >= 4.5 ? '#fff' : '#000'
}

/** What the layout draws: the app, the account, the sidebar, and where this page is in it. */
export function dashboard(ctx: pages.Context) {
  const { nonce, stock, scheme, version } = ctx.req.event.get('superdash')
  const meta = ctx.app.settings().meta
  const sidebar = menu(ctx)
  const item = sidebar.flatMap((s) => s.items).find((i) => i.current)
  const tab = item?.tabs.find((t) => t.current)
  return {
    nonce,
    stock,
    scheme,
    version,
    appName: meta.appName,
    accent: meta.accentColor || '#1055c9',
    onAccent: onColor(meta.accentColor || '#1055c9'),
    account: ctx.auth!.getString('email') || ctx.auth!.getString('username') || ctx.auth!.id,
    accountType: isSuperuser(ctx) ? 'superuser' : ctx.auth!.collection().name,
    superuser: isSuperuser(ctx),
    sidebar,
    item,
    tab,
  }
}
