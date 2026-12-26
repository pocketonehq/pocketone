<% const { list, q, pick, picks, rows, from } = data, { date, link } = require('api'), { how, reasons } = require('../_private/lists'), ui = require('ui')
const byTopic = list.name === 'topics', base = '/_/bulkmail/suppressions/' + list.name, looking = q || pick
const add = ui.button({ label: byTopic ? 'Unsubscribe someone' : 'Add address', icon: 'plus', primary: true, href: base + '/add', 'data-panel': true })
-%>
<% if (rows.length || looking) { %><% slot('actions', () => { %><%- add %><%- ui.menu({ title: 'More' }, ui.button({ label: 'Export as CSV', icon: 'download', href: base + '/export' + link(ctx, { page: '', tab: '' }) })) %><% }) %><% } -%>
<p class="lead"><%= byTopic ? 'These people unsubscribed from one topic. They still get mail about the others.' : 'These addresses get no campaigns. People who unsubscribe, and addresses that bounce or report spam, are added automatically.' %></p>
<% if (rows.length || looking) { -%>
<%- ui.search({ value: q, placeholder: 'Search, or check a whole address', label: 'Address', clear: link(ctx, { q: '', page: '' }), fields: { tab: byTopic ? 'topics' : '' } },
  ui.select({ name: list.field, 'aria-label': byTopic ? 'Topic' : 'Reason', value: pick, options: [{ value: '', label: byTopic ? 'Every topic' : 'Every reason' }, ...picks.map(([value, label]) => ({ value, label }))] })) %>
<% } -%>
<% if (data.checked) { %><div role="note"><%= data.checked %></div><% } -%>
<%- ui.table({
  columns: ['Address', { label: byTopic ? 'Topic' : 'Reason', nowrap: true }, { label: 'From', nowrap: true }, { label: 'Since', nowrap: true }],
  rows: rows.map((r) => {
    const c = from[r.campaign]
    return [
      ui.link(r.email, `${base}/${r.id}`, { 'data-panel': true }),
      [byTopic ? r.expand?.topic?.name : reasons[r.reason] ?? r.reason, ui.html('<br>'), ui.muted(how(r.source))],
      c ? [ui.link(c.name, c.href), c.template ? [ui.html('<br>'), ui.muted('Mail template')] : ''] : r.campaign ? ui.muted('Deleted') : '',
      date(r.created).slice(0, 10),
    ]
  }),
  empty: looking ? ui.empty({ title: 'Nothing matches.', icon: 'search-x' }) : ui.empty({ title: 'Nobody here yet', icon: 'mail-check' }, add),
}) %>
<%- include('pager', { page: data.page, last: data.last }) %>
<% if (!byTopic && rows.length) { %><%- ui.details('Who still gets notices about their account', ui.html("<p>Someone who unsubscribed still gets mail marked as a notice about their account, such as a billing change. An address that bounced, reported spam or was added by hand doesn't get that either.</p>")) %><% } -%>
