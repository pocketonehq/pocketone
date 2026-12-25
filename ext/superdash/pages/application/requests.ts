import { values } from 'appsettings'
import { meanwhile, print, refused } from 'api'
import { read, type Input } from 'inputs'
import { labels, newRule, sort, type Rule } from 'ratelimits'

const fields: Input[] = [
  { key: 'rateLimits.enabled', label: 'Limit how many requests one IP address can send', type: 'bool', help: 'The rules below count only while this is on. Superusers are never limited.' },
  { key: 'rateLimits.excludedIPs', label: 'IP addresses without limits', type: 'lines', help: 'One address or subnet per line, such as 10.0.0.0/8.' },
  { key: 'batch.enabled', label: 'Accept batch requests', type: 'bool', help: 'Lets an app create, update and delete several records in one request, which all succeed or all fail. Experimental in PocketBase.' },
  { key: 'batch.maxRequests', label: 'Most requests in a batch', type: 'number', min: 0, showIf: 'batch.enabled', required: true, help: 'Rate limits count each of them too.' },
  { key: 'batch.timeout', label: 'Longest time for a batch, in seconds', type: 'number', min: 0, showIf: 'batch.enabled', required: true },
  { key: 'batch.maxBodySize', label: 'Largest batch, in bytes', type: 'number', min: 0, showIf: 'batch.enabled', help: '0 is 128 MB.' },
  { key: 'trustedProxy.headers', label: 'Headers with the IP address', type: 'lines', help: 'One per line. The first one a request has is used. Leave it empty without a proxy.' },
  { key: 'trustedProxy.useLeftmostIP', label: 'Use the leftmost address when a header has several', type: 'bool', help: 'Off, the rightmost is used. That is usually the one to trust, but it depends on the proxy.' },
  { key: 'superuserIPs', label: 'IP addresses superusers can use', type: 'lines', placeholder: 'Any address', help: 'One address or subnet per line. Leave it empty for no limit.' },
]
const rulesKey = 'rateLimits.rules'
const all: Input[] = [...fields, { key: rulesKey, label: '', type: 'readonly' }] // the rules are read apart, by typedRules
const proxyHeaders = ['X-Forwarded-For', 'Fly-Client-IP', 'CF-Connecting-IP']

function typedRules(form: any): Rule[] {
  const column = (name: string): string[] => [...(form['rule.' + name] ?? [])].map(String)
  const number = (s: string) => (isFinite(Number(s)) ? Number(s) : s)
  const [max, seconds, audience] = ['maxRequests', 'duration', 'audience'].map(column)
  return column('label').map((label, i) => ({ label: label.trim(), maxRequests: number(max[i]), duration: number(seconds[i]), audience: audience[i] }))
}

/** What the API refused, by input. One of a list's lines goes with its list, and a rule's under rules, by its place. */
function place(errors: { [path: string]: string }, typed: any) {
  const own: any = {}, rules: any = {}, more: string[] = []
  for (const [path, message] of Object.entries(errors)) {
    const [, list, i, column] = /^(.+?)\.(\d+)(?:\.(\w+))?$/.exec(path) ?? []
    if (list === rulesKey && column) (rules[i] ??= {})[column] = message
    else if (list && fields.some((f) => f.key === list)) own[list] = (own[list] ? own[list] + ' ' : '') + `${typed[list][i]}: ${message}`
    else if (all.some((f) => f.key === path)) own[path] = message
    else more.push(`${path}: ${message}`)
  }
  return { errors: own, ruleErrors: rules, more }
}

export default {
  load(ctx) {
    const now = values(ctx, all)
    for (const f of all) if (f.type === 'lines' || f.key === rulesKey) now[f.key] ??= [] // null when never set
    sort(now[rulesKey])
    const trusted: string[] = now['trustedProxy.headers']
    const seen = [...trusted, 'CF-Connecting-IP', 'Fly-Client-IP', 'X-Forwarded-For'].find((h) => ctx.req.header(h))
    return {
      fields, values: now, was: print(now), errors: {}, ruleErrors: {}, labels: labels(ctx), ip: ctx.req.ip,
      proxy: { trusted, seen, suggested: seen ? [seen, ...proxyHeaders.filter((h) => h !== seen)] : proxyHeaders },
    }
  },
  post(ctx) {
    const now = ctx.data.values
    const { values: typed, errors } = read(ctx, all, now)
    const sent = ctx.req.event.request
    const rules = (typed[rulesKey] = typedRules(sent.postForm))
    const again = (more: any) => ({ values: typed, was: sent.postFormValue('was'), ...more })
    const refuse = (more: any) => (ctx.res.status(400), again(more))

    // the rows' buttons, without requests.js: nothing is saved yet
    if (sent.postFormValue('action') === 'add') {
      if (rules.push({ ...newRule }) === 1) typed['rateLimits.enabled'] = true
      return again({ unsaved: true })
    }
    const remove = sent.postFormValue('remove')
    if (remove) {
      rules.splice(Number(remove), 1)
      if (!rules.length) typed['rateLimits.enabled'] = false
      return again({ unsaved: true })
    }

    sort(rules)
    if (Object.keys(errors).length) return refuse({ problem: "This wasn't saved. Check the fields below.", errors })
    if (sent.postFormValue('was') !== ctx.data.was) return refuse({ problem: meanwhile, was: ctx.data.was })
    const changed = all.filter((f) => print(typed[f.key]) !== print(now[f.key])).map((f) => f.key)
    const ips = typed.superuserIPs
    if (changed.includes('superuserIPs') && ips.length && sent.postFormValue('confirm') !== print(ips)) return again({ confirm: print(ips) })
    const body: any = {}
    for (const key of changed) {
      const [section, name] = key.split('.')
      if (name) (body[section] ??= {})[name] = typed[key]
      else body[section] = typed[key]
    }
    try {
      if (changed.length) ctx.pb().settings.update(body)
    } catch (e) {
      const { problem, errors } = refused(e)
      return refuse({ problem, ...place(errors, typed) })
    }
    return ctx.res.redirect(ctx.req.url.pathname, { status: 303, flash: 'Saved.' })
  },
} satisfies pages.Handlers
