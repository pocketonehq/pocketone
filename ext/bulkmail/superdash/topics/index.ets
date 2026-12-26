<% const { rows } = data, { num } = require('api'), ui = require('ui')
const add = ui.button({ label: 'New topic', icon: 'plus', primary: true, href: '/_/bulkmail/topics/new', 'data-panel': true })
const at = (t, page = '') => '/_/bulkmail/topics/' + t.id + page
-%>
<%- include('problem') %>
<% if (rows.length) { -%>
<% slot('actions', () => { %><%- add %><% }) -%>
<p class="lead">What your campaigns are about. Readers can unsubscribe from one topic and keep the others, and see them in this order.</p>
<% } -%>
<form method="post">
<%- ui.table({
  columns: ['Topic', { label: 'Used by', numeric: true }, { label: 'Unsubscribed', numeric: true }, { label: 'More', end: true, unseen: true }],
  rows: rows.map((t, i) => [
    [ui.link(t.name, at(t), { 'data-panel': true }), t.description ? [ui.html('<br>'), ui.muted(t.description)] : ''], num(t.used),
    t.gone ? ui.link(num(t.gone), '/_/bulkmail/suppressions?tab=topics&topic=' + t.id, { 'aria-label': `${num(t.gone)} unsubscribed from ${t.name}` }) : '0',
    ui.menu({ title: 'More for ' + t.name },
      i ? ui.button({ label: 'Move up', icon: 'arrow-up', name: 'up', value: t.id }) : '',
      i < rows.length - 1 ? ui.button({ label: 'Move down', icon: 'arrow-down', name: 'down', value: t.id }) : '',
      ui.button({ label: 'Delete', icon: 'trash-2', danger: true, href: at(t, '/delete'), 'data-panel': 'small' })),
  ]),
  empty: ui.empty({ title: 'No topics yet', text: 'A topic is what a campaign is about, such as news or offers. Readers can unsubscribe from one and keep the others.', icon: 'tags' }, add),
}) %>
</form>
