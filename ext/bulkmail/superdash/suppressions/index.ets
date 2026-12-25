<% const { list, q, pick, picks, rows, from } = data, { count, date, link } = require('api'), { how, reasons } = require('../_private/lists'), ui = require('ui')
const byTopic = list.name === 'topics', base = '/_/bulkmail/suppressions/' + list.name
-%>
<% slot('actions', () => { %><%- ui.button({ label: byTopic ? 'Unsubscribe from a topic' : 'Add address', icon: 'plus', primary: true, href: base + '/add' }) %><% }) -%>
<p><% if (byTopic) { %>These addresses unsubscribed from one topic, by its unsubscribe link or on their preferences page. They still get the other topics' mail, and transactional mail.<% } else { %>These addresses get no campaign mail at all, whatever the audience says. Bounced, complained and hand-added addresses don't get transactional mail either. Addresses that unsubscribed still do. Bounces, complaints and unsubscribes from everything are added automatically.<% } %></p>
<%- ui.toolbar(
  ui.form({ role: 'search' },
    byTopic ? ui.html('<input type="hidden" name="tab" value="topics">') : '',
    ui.input({ type: 'search', name: 'q', value: q, placeholder: 'Search, or check a whole address', 'aria-label': 'Email' }),
    ui.select({ name: list.field, 'aria-label': byTopic ? 'Topic' : 'Reason', value: pick, options: [{ value: '', label: byTopic ? 'Every topic' : 'Every reason' }, ...picks.map(([value, label]) => ({ value, label }))] }),
    ui.button({ label: 'Search', icon: 'search' })),
  ui.spacer,
  ui.button({ label: 'Export CSV', icon: 'download', href: base + '/export' + link(ctx, { page: '', tab: '' }) })) %>
<% if (data.checked) { %><div role="status"><%= data.checked %></div><% } -%>
<% if (rows.length) { %><p><small><%= count(data.total, 'address', 'addresses') %></small></p><% } -%>
<%- ui.table({
  columns: ['Email', byTopic ? 'Topic' : 'Reason', 'How', 'From campaign', { label: 'When', nowrap: true }, { label: 'Remove', end: true, unseen: true }],
  rows: rows.map((r) => {
    const c = from[r.campaign]
    return [
      ui.link(r.email, `${base}/${r.id}`), byTopic ? r.expand?.topic?.name : reasons[r.reason] ?? r.reason, how(r.source),
      c ? [ui.link(c.name, c.href), c.template ? [' ', ui.muted('(mail template)')] : ''] : r.campaign ? ui.muted('Deleted') : '',
      date(r.created),
      ui.button({ label: byTopic ? 'Subscribe again' : 'Remove', small: true, href: `${base}/${r.id}/remove`, 'aria-label': byTopic ? `Subscribe ${r.email} again` : `Remove ${r.email}` }),
    ]
  }),
  empty: ui.empty({ title: q || pick ? 'Nothing matches.' : 'Nobody here yet.', icon: q || pick ? 'search-x' : 'mail-check' }),
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
