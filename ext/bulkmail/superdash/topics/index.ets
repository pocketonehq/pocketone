<% const { rows, errors } = data, { num } = require('api'), ui = require('ui')
const move = (t, name, label, icon, disabled) => ui.button({ icon, small: true, name, value: t.id, title: `Move ${t.name} ${label}`, disabled })
-%>
<p>Each campaign and mail template that isn't transactional has a topic. Its unsubscribe link removes the reader from that topic only. The footer's Settings link shows them the topics they've had mail about, in this order.</p>
<%- include('problem') %>
<form method="post">
<%- ui.table({
  columns: ['Name', 'Description', { label: 'Used by', numeric: true }, { label: 'Unsubscribed', numeric: true }, { label: 'Order', end: true }, { label: 'Delete', end: true, unseen: true }],
  rows: rows.map((t, i) => [
    ui.link(t.name, '/_/bulkmail/topics/' + t.id), t.description, num(t.used),
    ui.link(num(t.gone), '/_/bulkmail/suppressions?tab=topics&topic=' + t.id, { 'aria-label': `${num(t.gone)} unsubscribed from ${t.name}` }),
    [move(t, 'up', 'up', 'arrow-up', !i), ' ', move(t, 'down', 'down', 'arrow-down', i === rows.length - 1)],
    ui.button({ icon: 'trash-2', small: true, href: `/_/bulkmail/topics/${t.id}/delete`, title: 'Delete ' + t.name }),
  ]),
  empty: ui.empty({ title: 'No topics yet.', icon: 'tags' }),
}) %>
</form>
<%- ui.heading('New topic') %>
<form method="post">
<%- ui.input({ label: 'Name', name: 'name', value: data.name, required: true, placeholder: 'New sponsors', error: errors.name }) %>
<%- ui.input({ label: 'Description', name: 'description', value: data.description, help: 'Readers see it on their preferences page.', error: errors.description }) %>
<%- ui.buttons(ui.button({ label: 'Add topic', icon: 'plus', primary: true })) %>
</form>
