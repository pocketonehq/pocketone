<% const { typeOf } = require('./_private/llm'), { providers } = data.saved, ui = require('ui') -%>
<% if (!providers.length) { -%>
<%- ui.empty({ title: 'No AI providers yet.', text: 'Add a company that runs AI models, with your own key, and your app can call them.', icon: 'plug' }, ui.button({ label: 'Add provider', icon: 'plus', primary: true, href: '/_/llm/providers/new', 'data-panel': true })) %>
<% } else { -%>
<% slot('actions', () => { %><%- ui.button({ label: 'Add provider', icon: 'plus', primary: true, href: '/_/llm/providers/new', 'data-panel': true }) %><% }) -%>
<%- ui.lead("The companies that run your app's AI models, on your own keys.") %>
<%- ui.table({
  columns: ['Provider', 'Key', { label: 'More', end: true, unseen: true }],
  rows: providers.map((p) => [
    [ui.link(p.name, '/_/llm/providers/edit/' + p.name, { 'data-panel': true }), ui.html('<br>'), ui.muted(typeOf(data.saved, p.type)?.title ?? p.type)],
    p.keySet ? p.keyHint : ui.badge('No key', 'warn'),
    ui.menu({ title: 'More for ' + p.name },
      ui.button({ label: 'Test the key', icon: 'plug-zap', href: '/_/llm/providers/test/' + p.name, 'data-panel': 'small' }),
      ui.button({ label: 'Remove', icon: 'trash-2', danger: true, href: '/_/llm/providers/remove/' + p.name, 'data-panel': 'small' })),
  ]),
}) %>
<p class="help">Calls name a model with its provider first, as in <code><%= providers[0].name %>/…</code>.</p>
<% } -%>
