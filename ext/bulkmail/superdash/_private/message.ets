<%# A rendered message: message (to, from, subject, text), and href, the page that shows its HTML ('' when a button opens it). %>
<% const ui = require('ui') -%>
<%- ui.list([['Subject', message.subject], ['To', message.to], ['From', message.from]]) %>
<% if (href) { %><%- ui.buttons(ui.button({ label: 'Open the message in a new tab', icon: 'external-link', href, target: '_blank', rel: 'noopener' })) %><% } -%>
<details><summary>Text version</summary><pre><%= message.text %></pre></details>
