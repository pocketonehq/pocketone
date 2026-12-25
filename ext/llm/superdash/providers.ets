<% const { typeOf } = require('./_private/llm'), { providers } = data.saved, ui = require('ui') -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Add provider', icon: 'plus', primary: true, href: '/_/llm/providers/new' }) %><% }) -%>
<p>The companies whose AI models your pages can call with <code>$llm</code>, on your own keys.</p>
<%- ui.table({
  columns: ['Provider', 'Models are named', 'Key', { label: 'Test', end: true, unseen: true }, { label: 'Remove', end: true, unseen: true }],
  rows: providers.map((p) => [
    [ui.link(p.name, '/_/llm/providers/edit/' + p.name), ' ', ui.badge(typeOf(data.saved, p.type)?.title ?? p.type)],
    ui.mono(p.name + '/…'),
    p.keySet ? p.keyHint : ui.badge('No key', 'warn'),
    ui.form({ method: 'post', action: '/_/llm/providers/test/' + p.name }, ui.button({ label: 'Test', icon: 'plug-zap', small: true, 'data-stay': true, 'aria-label': 'Test ' + p.name }), ui.html(include('result'))),
    ui.button({ icon: 'trash-2', small: true, href: '/_/llm/providers/remove/' + p.name, title: 'Remove ' + p.name }),
  ]),
  empty: ui.empty({ title: 'No providers yet.', text: 'Add one to call its models.', icon: 'plug' }, ui.button({ label: 'Add provider', icon: 'plus', href: '/_/llm/providers/new' })),
}) %>
