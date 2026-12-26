// The sidebar and tabs, made of every folder's +superdash.ts.

import { icon as drawIcon } from './ui'

type Tab = { label: string; href: string; current?: 'page' | 'true' }
type Item = { label: string; icon: any; tabs: Tab[]; current?: 'page' | 'true' }
type Named = superdash.Options & { name: string }

// The sidebar's sections, which aren't links, and the usual items in each.
const sections = [
  { label: 'Data', items: ['Collections', 'Database'] },
  { label: 'Features', items: ['Mail', 'AI'] }, // and the items folders name themselves
  { label: 'Settings', items: ['Site', 'Billing', 'Access', 'System'] },
]

// The usual items' icons, and the one for an item whose folders name none.
const icons: { [item: string]: string } = {
  Collections: 'table-2', Database: 'database', Mail: 'mail', AI: 'sparkles', Site: 'globe', Billing: 'credit-card', Access: 'shield-check', System: 'server-cog',
}
const anyIcon = 'puzzle'

/** Whether the app hides what changes its collections (Site > Application), against accidents on a live app. */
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

function menu(ctx: pages.Context) {
  const here = ctx.req.url.pathname.replace(/\/$/, '') // decoded
  const found: Record<string, { order: number; tabs: Tab[]; icon?: string; folder: string }[]> = {}
  let current: Tab | undefined // the tab with the longest address this page is under
  let longest = 0
  let exact = false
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
    for (const { heading, order = 100, tabs, icon } of items) {
      const links = tabs.map(({ label, path }): Tab => {
        const tab: Tab = { label, href: href(name, path) }
        const at = path ? `/_/${name}/${path}` : `/_/${name}`
        if ((here === at || here.startsWith(at + '/')) && at.length > longest) {
          longest = at.length
          current = tab
          exact = here === at
        }
        return tab
      })
      ;(found[heading] ??= []).push({ order, tabs: links, icon, folder: name })
    }
  }
  if (current) current.current = exact ? 'page' : 'true'

  const item = (label: string): Item => {
    const parts = found[label].sort((a, b) => a.order - b.order)
    const tabs = parts.flatMap((p) => p.tabs)
    const at = tabs.findIndex((t) => t.current)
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
    return { label, icon, tabs, current: at < 0 ? undefined : at === 0 ? tabs[0].current : 'true' }
  }
  const usual = sections.flatMap((s) => s.items)
  const own = Object.keys(found).filter((h) => !usual.includes(h))
  return sections
    .map((s) => ({
      label: s.label,
      items: [...s.items, ...(s.label === 'Features' ? own : [])].filter((h) => found[h]?.length).map(item),
    }))
    .filter((s) => s.items.length)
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
