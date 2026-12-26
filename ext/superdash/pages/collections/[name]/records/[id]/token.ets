<% const ui = require('ui'), code = require('../../../../api-preview/_private/sample') -%>
<link rel="stylesheet" href="<%= asset('/api-preview/api-preview.css') %>">
<% if (data.problem) { %><%- ui.notice('bad', data.problem) %><% } -%>
<% if (data.token) { -%>
<p>This token signs in as <strong><%= data.name %></strong> for <%= data.minutes %> minutes. It isn't shown again.</p>
<textarea class="code" rows="4" readonly aria-label="Token"><%= data.token %></textarea>
<%- ui.buttons(ui.button({ label: 'Copy', icon: 'copy', type: 'button', primary: true, 'data-copy': data.token }), ui.button({ label: 'Done', href: data.about })) %>
<details><summary>How to use it</summary>
<p>Put the token in place of the dots. The address is the one this dashboard is open at.</p>
<% for (const e of data.examples) { -%>
<h3><%= e.label %></h3>
<%- code({ id: e.slug, text: e.text, copy: true }) %>
<p class="help"><a href="<%= e.docs %>" target="_blank" rel="noopener noreferrer"><%= e.label %> SDK docs</a></p>
<% } -%>
</details>
<% } else { -%>
<p>Makes a token that signs in to the app's API as <strong><%= data.name %></strong>, without their password. "Sign out everywhere" ends it early.</p>
<form method="post">
<%- ui.input({ label: 'Minutes it lasts', type: 'number', name: 'minutes', value: data.minutes, min: 0.1, step: 'any', required: true }) %>
<%- ui.buttons(ui.button({ label: 'Make token', icon: 'ticket', primary: true }), ui.button({ label: 'Cancel', href: data.about })) %>
</form>
<% } -%>
