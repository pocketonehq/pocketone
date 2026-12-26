<%
const L = require('./_private/logs'), ui = require('ui'), { log } = data
const rows = [{ key: 'level', text: L.level(log.level), copy: log.level }, { key: 'created', text: log.created }, { key: 'message', text: log.message },
  ...L.details(log).map((d) => ({ ...d, key: 'data.' + d.key })), { key: 'id', text: log.id }]
const copy = (r) => ui.button({ icon: 'copy', small: true, type: 'button', title: 'Copy ' + r.key, 'data-copy': r.copy ?? r.text })
const value = (r) =>
  r.text === '' ? ui.muted('N/A')
    : r.code ? ui.code(r.text, { lang: 'json' })
    : r.key === 'data.error' ? ui.notice('bad', r.text, ' ', copy(r))
    : r.key === 'level' ? [ui.badge(r.text, log.level >= 8 ? 'bad' : log.level >= 4 ? 'warn' : undefined), ' ', copy(r)]
    : [r.text, ' ', copy(r)]
-%>
<link rel="stylesheet" href="<%= asset('/logs/logs.css') %>">
<% slot('actions', () => { -%>
<%- ui.menu({ title: 'More' },
  ui.button({ label: 'Copy JSON', icon: 'copy', type: 'button', 'data-copy-from': 'json' }),
  ui.button({ label: 'Download JSON', icon: 'download', href: '/_/logs/download?id=' + encodeURIComponent(log.id), download: '' })) %>
<% }) -%>
<div class="entry"><%- ui.list(rows.map((r) => [r.key, value(r)])) %></div>
<details><summary>As JSON</summary>
<%- ui.code(JSON.stringify(log, null, 2), { lang: 'json', id: 'json' }) %>
</details>
<%- include('code') %>
